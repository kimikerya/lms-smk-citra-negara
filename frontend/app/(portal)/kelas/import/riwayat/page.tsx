import { ButtonLink } from "@/components/ui/button";
import { requireAdmin } from "@/lib/admin";
import { authorizedData } from "@/modules/auth/session";

type ImportHistoryItem = { id: number; action: string; status: string; actor: string; filename: string; rows: number; succeeded: number; failed: number; created_at: string };

export const metadata = { title: "Riwayat Import" };

export default async function ImportHistoryPage() {
  await requireAdmin();
  const result = await authorizedData<{ data: ImportHistoryItem[] }>("/api/import-history");
  return <><div className="page-heading"><div><h1>Riwayat Import</h1><p>Riwayat impor akun, kelas, dan anggota kelas.</p></div><ButtonLink variant="primary" href="/kelas/import">Import kelas</ButtonLink></div>
    {!result.data.length ? <section className="panel"><h2>Belum ada riwayat</h2><p>Hasil impor akan muncul di sini. Isi berkas dan data pribadi tidak disimpan dalam riwayat.</p></section> :
      <section className="panel table-panel"><div className="table-scroll"><table><thead><tr><th>Waktu</th><th>Status</th><th>Jenis import</th><th>Berkas</th><th>Diunggah oleh</th><th>Baris berhasil</th><th>Baris gagal</th></tr></thead><tbody>{result.data.map(item => <tr key={item.id}><td>{item.created_at}</td><td>{item.status}</td><td>{item.action.startsWith("users_") ? "Akun" : item.action.startsWith("classes_") ? "Kelas" : "Anggota kelas"}</td><td>{item.filename || "—"}</td><td>{item.actor || "Akun tidak tersedia"}</td><td>{item.succeeded}</td><td>{item.failed}</td></tr>)}</tbody></table></div></section>}
    <div className="back-link"><ButtonLink href="/kelas">Kembali ke kelas</ButtonLink><ButtonLink href="/pengguna">Pengguna</ButtonLink></div>
  </>;
}
