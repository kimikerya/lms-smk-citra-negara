"use client";

import { useState } from "react";
import { ActionForm, Field, SelectField, TextField } from "@/components/ui/form";
import { Button, ButtonLink } from "@/components/ui/button";
import { normalizeHeader, parseTabularText, tableToCSV } from "@/modules/users/csv";
import { importClassData, previewClassImport, type ClassImportMode, type ClassImportRow, type ImportValidation } from "./import-actions";
import type { Option } from "./types";

type Sheet = { name: string; source: string };
type Table = { records: string[][] };
type Column = { key: keyof ClassImportRow; label: string; required: boolean; aliases: string[] };

const columns: Record<ClassImportMode, Column[]> = {
  classes: [
    { key: "title", label: "Nama kelas", required: true, aliases: ["nama kelas", "rombel", "kelas", "class name"] },
    { key: "academic_year", label: "Tahun ajaran", required: true, aliases: ["tahun ajaran", "tahun pelajaran", "academic year"] },
    { key: "education_level", label: "Jenjang", required: true, aliases: ["jenjang", "tingkat pendidikan", "education level"] },
    { key: "major", label: "Jurusan", required: true, aliases: ["jurusan", "kompetensi keahlian", "program keahlian", "major"] },
    { key: "grade_level", label: "Tingkat kelas", required: true, aliases: ["tingkat", "tingkat kelas", "grade", "grade level"] },
    { key: "room", label: "Ruang (opsional)", required: false, aliases: ["ruang", "ruang kelas", "room"] },
  ],
  members: [
    { key: "class_title", label: "Nama kelas / rombel", required: true, aliases: ["nama kelas", "rombel", "kelas", "class name"] },
    { key: "academic_year", label: "Tahun ajaran", required: true, aliases: ["tahun ajaran", "tahun pelajaran", "academic year"] },
    { key: "major", label: "Jurusan", required: true, aliases: ["jurusan", "kompetensi keahlian", "program keahlian", "major"] },
    { key: "grade_level", label: "Tingkat kelas (opsional)", required: false, aliases: ["tingkat", "tingkat kelas", "grade", "grade level"] },
    { key: "nis", label: "NIS siswa", required: true, aliases: ["nis", "nis siswa", "nomor induk", "nomor induk siswa"] },
  ],
};

function autoMapping(headers: string[], mode: ClassImportMode) {
  const mapped: Record<string, string> = {};
  for (const column of columns[mode]) {
    const index = headers.findIndex((header, i) => column.aliases.includes(normalizeHeader(header)) && !Object.values(mapped).includes(String(i)));
    mapped[column.key] = index < 0 ? "" : String(index);
  }
  return mapped;
}

function csvCell(value: string) {
  const safe = /^[\s]*[=+\-@]/.test(value) ? `'${value}` : value;
  return `"${safe.replaceAll('"', '""')}"`;
}

export function ClassImportForm({ levels, imported, importedMode }: { levels: Option[]; imported?: string; importedMode?: string }) {
  const [mode, setMode] = useState<ClassImportMode>("classes");
  const [fileName, setFileName] = useState("");
  const [pasted, setPasted] = useState("");
  const [table, setTable] = useState<Table | null>(null);
  const [sheets, setSheets] = useState<Sheet[]>([]);
  const [sheetIndex, setSheetIndex] = useState("0");
  const [headerIndex, setHeaderIndex] = useState(0);
  const [mapping, setMapping] = useState<Record<string, string>>({});
  const [defaultEducationLevel, setDefaultEducationLevel] = useState(levels.length === 1 ? levels[0].name : "");
  const [mappedRows, setMappedRows] = useState<ClassImportRow[]>([]);
  const [validation, setValidation] = useState<ImportValidation | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  function prepare(source: string, name: string) {
    setError("");
    try {
      const records = parseTabularText(source);
      if (records.length < 2) throw new Error("Berkas harus memiliki judul kolom dan minimal satu baris data.");
      setTable({ records });
      setFileName(name);
      setHeaderIndex(0);
      setMapping(autoMapping(records[0], mode));
      setMappedRows([]);
      setValidation(null);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Berkas belum dapat dibaca.");
    }
  }

  function changeMode(next: ClassImportMode) {
    setMode(next);
    setTable(null);
    setSheets([]);
    setMappedRows([]);
    setValidation(null);
    setError("");
  }

  async function upload(file: File) {
    setBusy(true); setError(""); setTable(null); setSheets([]);
    try {
      if (/\.xlsx$/i.test(file.name)) {
        if (file.size > 1_000_000) throw new Error("Berkas Excel maksimal 1 MB.");
        const { default: readWorkbook } = await import("read-excel-file/browser");
        let workbook;
        try { workbook = await readWorkbook(file, { trim: false, parseNumber: value => value }); }
        catch { throw new Error("Excel belum dapat dibaca. Gunakan .xlsx tanpa kata sandi atau tempel tabelnya."); }
        const parsed = workbook.map(sheet => {
          const width = Math.max(0, ...sheet.data.map(row => row.length));
          const records = sheet.data.map(row => Array.from({ length: width }, (_, index) => {
            const value = row[index];
            return value instanceof Date ? value.toISOString().slice(0, 10) : String(value ?? "");
          }));
          return { name: sheet.sheet, source: tableToCSV(records) };
        });
        if (!parsed.length) throw new Error("Berkas Excel tidak memiliki sheet.");
        setSheets(parsed);
        setSheetIndex("0");
        setFileName(file.name);
      } else if (/\.csv$/i.test(file.name)) {
        if (file.size > 100_000) throw new Error("Berkas CSV maksimal 100 KB.");
        prepare(await file.text(), file.name);
      } else {
        throw new Error("Gunakan berkas .xlsx atau .csv. Untuk .xls lama, simpan sebagai .xlsx atau tempel tabelnya.");
      }
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Berkas belum dapat dibaca.");
    } finally {
      setBusy(false);
    }
  }

  async function validateMapping() {
    setError("");
    setValidation(null);
    if (!table) return;
    const configured = columns[mode];
    if (configured.some(column => column.required && !mapping[column.key] && !(column.key === "education_level" && defaultEducationLevel))) {
      setError("Petakan semua kolom wajib sebelum melanjutkan.");
      return;
    }
    const selected = configured.map(column => mapping[column.key]).filter(Boolean);
    if (new Set(selected).size !== selected.length) {
      setError("Satu kolom Excel hanya boleh dipetakan ke satu kolom LMS.");
      return;
    }
    const rawRows = table.records.slice(headerIndex + 1).filter(row => row.some(value => value.trim()));
    if (!rawRows.length || rawRows.length > 100) {
      setError("Import menerima 1–100 baris data.");
      return;
    }
    const result = rawRows.map(record => {
      const row: ClassImportRow = {};
      for (const column of configured) {
        row[column.key] = mapping[column.key] ? (record[Number(mapping[column.key])] ?? "").trim() :
          column.key === "education_level" ? defaultEducationLevel : "";
      }
      return row;
    });
    setMappedRows(result);
    setBusy(true);
    try {
      const response = await previewClassImport(mode, result, fileName, headerIndex + 1);
      setValidation(response);
      if (response.error) setError(response.error);
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "Validasi belum dapat dilakukan.");
    } finally {
      setBusy(false);
    }
  }

  function downloadErrors() {
    if (!validation) return;
    const csv = [
      ["Baris", "Kesalahan"],
      ...validation.rows.filter(row => row.errors.length).map(row => [String(row.row), row.errors.join("; ")]),
    ].map(row => row.map(csvCell).join(",")).join("\r\n");
    const url = URL.createObjectURL(new Blob(["\uFEFF" + csv], { type: "text/csv;charset=utf-8" }));
    const a = document.createElement("a"); a.href = url; a.download = "laporan-error-import.csv"; a.click(); URL.revokeObjectURL(url);
  }

  function downloadTemplate() {
    const header = columns[mode].map(column => column.label.replace(" (opsional)", ""));
    const csv = header.map(csvCell).join(",") + "\r\n";
    const url = URL.createObjectURL(new Blob(["\uFEFF" + csv], { type: "text/csv;charset=utf-8" }));
    const a = document.createElement("a"); a.href = url; a.download = mode === "classes" ? "template-kelas.csv" : "template-anggota-kelas.csv"; a.click(); URL.revokeObjectURL(url);
  }

  const rowErrors = new Map((validation?.rows ?? []).map(row => [row.row, row.errors]));
  const hasErrors = validation?.rows.some(row => row.errors.length) ?? false;
  const headers = table?.records[headerIndex] ?? [];
  const dataRows = table?.records.slice(headerIndex + 1).filter(row => row.some(value => value.trim())) ?? [];

  return <>
    {imported && <p className="form-message success" role="status">{importedMode === "members" ? `${imported} keanggotaan kelas` : `${imported} kelas`} berhasil diimpor.</p>}
    <ol className="import-steps"><li aria-current={!table ? "step" : undefined}>1. Pilih berkas</li><li aria-current={table ? "step" : undefined}>2. Mapping & validasi</li><li>3. Simpan</li></ol>
    {!table ? <>
      <section className="panel">
        <div className="section-heading"><div><h2>Import data kelas</h2><p className="muted">Hanya administrator yang dapat menjalankan import.</p></div><div className="button-row"><Button onClick={downloadTemplate}>Unduh template</Button><ButtonLink href="/kelas/import/riwayat">Riwayat import</ButtonLink><ButtonLink href="/kelas">Kembali ke kelas</ButtonLink></div></div>
        <SelectField label="Jenis import" value={mode} onChange={event => changeMode(event.target.value as ClassImportMode)}><option value="classes">Kelas baru</option><option value="members">Anggota kelas yang sudah ada</option></SelectField>
        {mode === "classes" ? <p>Gunakan satu baris untuk setiap kelas. Tahun ajaran, jenjang, dan jurusan harus sudah tersedia di LMS. Kelas yang sudah terdaftar tidak dibuat ulang.</p> : <p>Gunakan satu baris untuk setiap siswa. Kelas dicocokkan berdasarkan nama kelas, tahun ajaran, dan jurusan; NIS harus milik siswa aktif.</p>}
        <p className="muted">Maksimal 100 baris per import. Excel maksimal 1 MB; CSV dan tabel tempelan maksimal 100 KB. Format ID seperti NIS sebagai Teks agar nol di depan tidak hilang.</p>
        <Field label="Berkas Excel atau CSV" type="file" accept=".xlsx,.csv,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" disabled={busy} onChange={event => { const file = event.target.files?.[0]; event.target.value = ""; if (file) void upload(file); }} />
        {busy && <p role="status">Membaca berkas…</p>}
        {!!sheets.length && <div><SelectField label="Sheet Excel" value={sheetIndex} onChange={event => setSheetIndex(event.target.value)}>{sheets.map((sheet, index) => <option key={index} value={index}>{sheet.name}</option>)}</SelectField><Button variant="primary" onClick={() => { const sheet = sheets[Number(sheetIndex)]; if (sheet) prepare(sheet.source, `${fileName} · ${sheet.name}`); }}>Pilih sheet</Button></div>}
      </section>
      <section className="panel"><h2>Tempel tabel Excel</h2><p>Salin tabel beserta judul kolom dari Excel atau Google Sheets.</p><TextField label="Tabel kelas" rows={6} maxLength={100000} value={pasted} onChange={event => setPasted(event.target.value)} placeholder={mode === "classes" ? "Nama Kelas\tTingkat\tJurusan\tTahun Pelajaran" : "Rombel\tTahun Pelajaran\tJurusan\tNIS"} /><Button variant="primary" disabled={busy || !pasted.trim()} onClick={() => prepare(pasted, "Tabel Excel")}>Gunakan tabel</Button></section>
      {error && <p role="alert" className="form-message error">{error}</p>}
    </> : <>
      <section className="panel"><div className="section-heading"><div><h2>Cocokkan kolom Excel</h2><p className="muted">{fileName} · {dataRows.length} baris</p></div><Button onClick={() => { setTable(null); setValidation(null); setSheets([]); setError(""); }}>Pilih berkas lain</Button></div>
        <SelectField label="Baris judul kolom" value={String(headerIndex)} onChange={event => { const index = Number(event.target.value); setHeaderIndex(index); setMapping(autoMapping(table.records[index] ?? [], mode)); setValidation(null); }}><option value="0">Baris 1</option>{table.records.slice(1, Math.min(10, table.records.length - 1)).map((_, index) => <option key={index + 1} value={index + 1}>Baris {index + 2}</option>)}</SelectField>
        {mode === "classes" && <SelectField label="Jenjang default jika tidak ada di Excel" value={defaultEducationLevel} onChange={event => setDefaultEducationLevel(event.target.value)}><option value="">Pilih jenjang default</option>{levels.map(level => <option key={level.id} value={level.name}>{level.name}</option>)}</SelectField>}
        <div className="form-grid">{columns[mode].map(column => <SelectField key={column.key} label={column.label} value={mapping[column.key] ?? ""} onChange={event => { setMapping(current => ({ ...current, [column.key]: event.target.value })); setValidation(null); }}><option value="">Tidak dipetakan</option>{headers.map((header, index) => <option key={index} value={String(index)}>{header || `Kolom ${index + 1}`}</option>)}</SelectField>)}</div>
        {error && <p role="alert" className="form-message error">{error}</p>}
        <Button variant="primary" disabled={busy} onClick={() => void validateMapping()}>{busy ? "Memvalidasi…" : "Pratinjau dan validasi"}</Button>
      </section>
      {validation && <section className="panel table-panel"><div className="table-toolbar"><h2>Pratinjau hasil mapping</h2><span>{mappedRows.length} baris</span></div><div className="table-scroll"><table><thead><tr>{columns[mode].map(column => <th key={column.key}>{column.label}</th>)}<th>Validasi</th></tr></thead><tbody>{mappedRows.map((row, index) => { const messages = rowErrors.get(index + headerIndex + 2) ?? []; return <tr key={index}>{columns[mode].map(column => <td key={column.key}>{String(row[column.key] ?? "") || "—"}</td>)}<td>{messages.length ? <span className="validation-error">{messages.join("; ")}</span> : <span className="badge">Valid</span>}</td></tr>; })}</tbody></table></div></section>}
      {validation && hasErrors && <><p role="alert" className="form-message error">Perbaiki data sumber, lalu unggah dan validasi ulang. Tidak ada data yang disimpan.</p><Button onClick={downloadErrors}>Unduh laporan kesalahan</Button></>}
      {validation?.valid && !hasErrors && <ActionForm key={`${mode}:${fileName}`} action={importClassData} submitLabel={mode === "classes" ? `Simpan ${mappedRows.length} kelas` : `Tambahkan ${mappedRows.length} siswa`}>
        <input type="hidden" name="mode" value={mode} /><input type="hidden" name="filename" value={fileName} /><input type="hidden" name="header_row" value={headerIndex + 1} /><input type="hidden" name="rows" value={JSON.stringify(mappedRows)} />
      </ActionForm>}
    </>}
    <div className="back-link"><ButtonLink href="/kelas">Kembali ke kelas</ButtonLink><ButtonLink href="/kelas/import/riwayat">Riwayat import</ButtonLink></div>
  </>;
}
