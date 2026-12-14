"use server";

import { revalidatePath } from "next/cache";
import { redirect } from "next/navigation";
import { backend } from "@/lib/api";
import { formText, mutationError, requireAdmin } from "@/lib/admin";
import type { FormState } from "@/components/ui/form";

export type ClassImportMode = "classes" | "members";
export type ClassImportRow = {
  title?: string;
  academic_year?: string;
  education_level?: string;
  major?: string;
  grade_level?: string;
  room?: string;
  class_title?: string;
  nis?: string;
};
export type ImportValidation = { valid: boolean; rows: { row: number; errors: string[] }[]; error?: string };

function isClassImportRow(value: unknown): value is ClassImportRow {
  const allowed = new Set(["title", "academic_year", "education_level", "major", "grade_level", "room", "class_title", "nis"]);
  if (!value || typeof value !== "object" || Array.isArray(value)) return false;
  return Object.entries(value).every(([key, item]) => allowed.has(key) && typeof item === "string" && item.length <= 200);
}

export async function previewClassImport(mode: ClassImportMode, rows: ClassImportRow[], filename: string, headerRow: number): Promise<ImportValidation> {
  const session = await requireAdmin();
  try {
    return await backend<ImportValidation>("/api/classes/import/preview", {
      token: session.token, method: "POST", timeout: 15_000, body: { mode, rows, filename, header_row: headerRow },
    });
  } catch (error) {
    return { valid: false, rows: [], error: mutationError(error) };
  }
}

export async function importClassData(_previous: FormState, data: FormData): Promise<FormState> {
  const session = await requireAdmin();
  const mode = formText(data, "mode");
  if (mode !== "classes" && mode !== "members") return { error: "Jenis import tidak valid." };
  const headerRow = Number(formText(data, "header_row"));
  if (!Number.isInteger(headerRow) || headerRow < 1 || headerRow > 10) return { error: "Baris judul kolom tidak valid." };
  let rows: ClassImportRow[];
  try {
    const parsed: unknown = JSON.parse(formText(data, "rows"));
    if (!Array.isArray(parsed) || parsed.length < 1 || parsed.length > 100 || !parsed.every(isClassImportRow)) {
      return { error: "Data import harus berisi 1–100 baris." };
    }
    rows = parsed;
  } catch {
    return { error: "Data import tidak dapat dibaca. Silakan ulangi pratinjau." };
  }
  let count: number;
  try {
    const result = await backend<{ classes_created?: number; members_added?: number }>("/api/classes/import", {
      token: session.token, method: "POST", timeout: 20_000,
      body: { mode, rows, filename: formText(data, "filename"), header_row: headerRow },
    });
    count = mode === "classes" ? result.classes_created ?? 0 : result.members_added ?? 0;
  } catch (error) {
    return { error: mutationError(error) };
  }
  revalidatePath("/kelas", "layout");
  revalidatePath("/dashboard");
  redirect(`/kelas/import?imported=${count}&mode=${mode}`);
}
