import { TeacherClasses } from "@/modules/teacher/classes";
import { MonitoringClasses } from "@/modules/monitoring/classes";
import { monitoringClasses } from "@/modules/monitoring/data";
import { teacherClasses } from "@/modules/teacher/data";
import { StudentClasses } from "@/modules/student/classes";
import { studentClasses } from "@/modules/student/data";
import { authorizedData, requireSession } from "@/modules/auth/session";
import { ButtonLink } from "@/components/ui/button";
import { ClassManagement } from "@/modules/classes/class-management";
import { ClassList } from "@/modules/classes/class-list";
import type { Classroom, AcademicOptions } from "@/modules/classes/types";
export const metadata = { title: "Kelas" };
export default async function ClassesPage({searchParams}:{searchParams:Promise<{deleted?:string;kelas?:string;subject?:string;imported?:string;mode?:string}>}) {
  const {deleted,kelas,subject,imported,mode}=await searchParams;
  const { identity } = await requireSession();
  if (["curriculum", "principal"].includes(identity.role)) return <MonitoringClasses items={await monitoringClasses()} />;
  if (identity.role === "teacher") return <TeacherClasses items={await teacherClasses()} userID={identity.user_id}/>;
  if (identity.role === "student") return <><StudentClasses key={kelas} items={await studentClasses()} selectedID={Number(kelas)} />{subject === "unavailable" && <p className="form-message" role="status">Mata pelajaran tersebut sudah tidak dibagikan ke kelas ini. Pilih mata pelajaran yang tersedia.</p>}</>;
  const { data } = await authorizedData<{ data: Classroom[] }>("/api/classes");
  if (identity.role === "admin") {
    const options = await authorizedData<AcademicOptions>("/api/academic-options");
    return <><div className="page-heading"><div><span className="eyebrow">ADMINISTRASI SEKOLAH</span><h1>Manajemen Kelas</h1><p>Kelola kelas, siswa, dan penugasan guru.</p></div><div className="button-row"><ButtonLink href="/kelas/import">Import Excel</ButtonLink><ButtonLink href="/kelas/import/riwayat">Riwayat import</ButtonLink><ButtonLink variant="primary" href="/kelas/baru">Buat kelas baru</ButtonLink></div></div>{deleted === "1" && <p className="form-message success" role="status">Kelas dihapus dari daftar aktif. Riwayat tetap tersimpan.</p>}{imported && <p className="form-message success" role="status">{mode === "members" ? `${imported} keanggotaan kelas` : `${imported} kelas`} berhasil diimpor.</p>}<ClassManagement classes={data} options={options} /></>;
  }
  return <><div className="page-heading"><div><span className="eyebrow">RUANG BELAJAR</span><h1>Kelas</h1><p>Daftar kelas sesuai keanggotaan dan akses akun Anda.</p></div><div className="button-row"><span className="count-pill">{data.length} kelas</span></div></div><section className="panel"><ClassList items={data}  /></section></>;
}
