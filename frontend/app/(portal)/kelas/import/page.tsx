import { requireAdmin } from "@/lib/admin";
import { authorizedData } from "@/modules/auth/session";
import { ClassImportForm } from "@/modules/classes/import-form";
import type { AcademicOptions } from "@/modules/classes/types";

export const metadata = { title: "Import Kelas" };

export default async function ImportClassesPage({ searchParams }: { searchParams: Promise<{ imported?: string; mode?: string }> }) {
  await requireAdmin();
  const { imported, mode } = await searchParams;
  const options = await authorizedData<AcademicOptions>("/api/academic-options");
  return <><div className="page-heading"><div><h1>Import Kelas</h1><p>Petakan format Excel sekolah, validasi data, lalu simpan secara aman.</p></div></div><ClassImportForm levels={options.levels} imported={imported} importedMode={mode} /></>;
}
