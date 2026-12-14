package classroom

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"lms-website-be/internal/database"
	"lms-website-be/internal/middleware"
)

type ImportRow struct {
	Title        string `json:"title"`
	AcademicYear string `json:"academic_year"`
	Education    string `json:"education_level"`
	Major        string `json:"major"`
	GradeLevel   string `json:"grade_level"`
	Room         string `json:"room"`
	ClassTitle   string `json:"class_title"`
	StudentNIS   string `json:"nis"`
}

type ImportRequest struct {
	Mode      string      `json:"mode"`
	Filename  string      `json:"filename"`
	HeaderRow int         `json:"header_row"`
	Rows      []ImportRow `json:"rows"`
}

type ImportRowResult struct {
	Row    int      `json:"row"`
	Errors []string `json:"errors"`
}

type ImportPreview struct {
	Valid bool              `json:"valid"`
	Rows  []ImportRowResult `json:"rows"`
}

type resolvedImportRow struct {
	row       ImportRow
	classID   uint64
	studentID uint64
	yearID    uint64
	levelID   uint64
	majorID   uint64
	grade     uint8
}

type classImportValidationError struct{ preview ImportPreview }

func (e classImportValidationError) Error() string {
	return "Periksa kembali baris yang ditandai sebelum mengimpor."
}

func safeImportFilename(value string) string {
	if value == "" {
		return ""
	}
	value = filepath.Base(strings.ReplaceAll(value, "\\", "/"))
	value = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, value)
	if utf8.RuneCountInString(value) > 120 {
		value = string([]rune(value)[:120])
	}
	return value
}

func validateImport(ctx context.Context, q database.Querier, in ImportRequest) (ImportPreview, []resolvedImportRow, error) {
	preview := ImportPreview{Valid: true, Rows: make([]ImportRowResult, len(in.Rows))}
	resolved := make([]resolvedImportRow, len(in.Rows))
	if in.Mode != "classes" && in.Mode != "members" {
		return preview, nil, membershipError("Jenis import tidak valid.")
	}
	if len(in.Rows) == 0 || len(in.Rows) > 100 {
		return preview, nil, membershipError("Import menerima 1–100 baris per berkas.")
	}
	if in.HeaderRow < 0 || in.HeaderRow > 10 {
		return preview, nil, membershipError("Baris judul kolom tidak valid.")
	}

	seen := make(map[string]int, len(in.Rows))
	for i, row := range in.Rows {
		headerRow := in.HeaderRow
		if headerRow < 1 {
			headerRow = 1
		}
		out := ImportRowResult{Row: i + headerRow + 1, Errors: []string{}}
		switch in.Mode {
		case "classes":
			row.Title = strings.TrimSpace(row.Title)
			row.AcademicYear = strings.TrimSpace(row.AcademicYear)
			row.Education = strings.TrimSpace(row.Education)
			row.Major = strings.TrimSpace(row.Major)
			row.Room = strings.TrimSpace(row.Room)
			if row.Title == "" || utf8.RuneCountInString(row.Title) > 100 {
				out.Errors = append(out.Errors, "Nama kelas wajib diisi (maksimal 100 karakter).")
			}
			if row.AcademicYear == "" {
				out.Errors = append(out.Errors, "Tahun ajaran wajib diisi.")
			} else if utf8.RuneCountInString(row.AcademicYear) > 20 {
				out.Errors = append(out.Errors, "Tahun ajaran maksimal 20 karakter.")
			} else if err := q.QueryRowContext(ctx, "SELECT id FROM academic_years WHERE name=?", row.AcademicYear).Scan(&resolved[i].yearID); errors.Is(err, sql.ErrNoRows) {
				out.Errors = append(out.Errors, "Tahun ajaran tidak ditemukan.")
			} else if err != nil {
				return preview, nil, err
			}
			if row.Education == "" {
				out.Errors = append(out.Errors, "Jenjang wajib diisi.")
			} else if utf8.RuneCountInString(row.Education) > 20 {
				out.Errors = append(out.Errors, "Jenjang maksimal 20 karakter.")
			} else if err := q.QueryRowContext(ctx, "SELECT id FROM education_levels WHERE name=?", row.Education).Scan(&resolved[i].levelID); errors.Is(err, sql.ErrNoRows) {
				out.Errors = append(out.Errors, "Jenjang tidak ditemukan.")
			} else if err != nil {
				return preview, nil, err
			}
			if row.Major == "" {
				out.Errors = append(out.Errors, "Jurusan wajib diisi.")
			} else if utf8.RuneCountInString(row.Major) > 100 {
				out.Errors = append(out.Errors, "Jurusan maksimal 100 karakter.")
			} else {
				var majorIDs []uint64
				rows, err := q.QueryContext(ctx, "SELECT id FROM majors WHERE is_active=TRUE AND (name=? OR code=?)", row.Major, row.Major)
				if err != nil {
					return preview, nil, err
				}
				for rows.Next() {
					var id uint64
					if err := rows.Scan(&id); err != nil {
						rows.Close()
						return preview, nil, err
					}
					majorIDs = append(majorIDs, id)
				}
				err = rows.Err()
				rows.Close()
				if err != nil {
					return preview, nil, err
				}
				if len(majorIDs) == 0 {
					out.Errors = append(out.Errors, "Jurusan tidak ditemukan atau tidak aktif.")
				} else if len(majorIDs) > 1 {
					out.Errors = append(out.Errors, "Kode/nama jurusan cocok dengan lebih dari satu jurusan.")
				} else {
					resolved[i].majorID = majorIDs[0]
				}
			}
			grade, err := parseGrade(row.GradeLevel)
			if err != nil {
				out.Errors = append(out.Errors, "Tingkat kelas harus berupa angka 1–12.")
			} else {
				resolved[i].grade = grade
			}
			if utf8.RuneCountInString(row.Room) > 50 {
				out.Errors = append(out.Errors, "Ruang maksimal 50 karakter.")
			}
			if len(out.Errors) == 0 {
				var lockedYear uint64
				if err := q.QueryRowContext(ctx, "SELECT id FROM academic_years WHERE id=? FOR UPDATE", resolved[i].yearID).Scan(&lockedYear); err != nil {
					return preview, nil, err
				}
				key := fmt.Sprintf("%d:%d:%d:%d:%s", resolved[i].yearID, resolved[i].levelID, resolved[i].majorID, resolved[i].grade, strings.ToLower(row.Title))
				if previous, ok := seen[key]; ok {
					out.Errors = append(out.Errors, fmt.Sprintf("Kelas duplikat dengan baris %d.", previous))
				} else {
					seen[key] = out.Row
					var existingID uint64
					err := q.QueryRowContext(ctx, `SELECT id FROM classes WHERE academic_year_id=? AND education_level_id=? AND major_id=? AND grade_level=? AND title=? AND status='active' LIMIT 1 FOR UPDATE`, resolved[i].yearID, resolved[i].levelID, resolved[i].majorID, resolved[i].grade, row.Title).Scan(&existingID)
					if err != nil && !errors.Is(err, sql.ErrNoRows) {
						return preview, nil, err
					}
					if err == nil {
						out.Errors = append(out.Errors, "Kelas dengan identitas tersebut sudah terdaftar.")
					}
				}
			}
			resolved[i].row = row
		case "members":
			row.ClassTitle = strings.TrimSpace(row.ClassTitle)
			row.AcademicYear = strings.TrimSpace(row.AcademicYear)
			row.Major = strings.TrimSpace(row.Major)
			row.StudentNIS = strings.TrimSpace(row.StudentNIS)
			if row.ClassTitle == "" {
				out.Errors = append(out.Errors, "Nama kelas wajib diisi.")
			} else if utf8.RuneCountInString(row.ClassTitle) > 100 {
				out.Errors = append(out.Errors, "Nama kelas maksimal 100 karakter.")
			}
			if row.AcademicYear == "" {
				out.Errors = append(out.Errors, "Tahun ajaran wajib diisi.")
			} else if utf8.RuneCountInString(row.AcademicYear) > 20 {
				out.Errors = append(out.Errors, "Tahun ajaran maksimal 20 karakter.")
			}
			if row.Major == "" {
				out.Errors = append(out.Errors, "Jurusan wajib diisi.")
			} else if utf8.RuneCountInString(row.Major) > 100 {
				out.Errors = append(out.Errors, "Jurusan maksimal 100 karakter.")
			}
			if row.StudentNIS == "" {
				out.Errors = append(out.Errors, "NIS siswa wajib diisi.")
			} else if len(row.StudentNIS) > 50 {
				out.Errors = append(out.Errors, "NIS maksimal 50 karakter.")
			}
			if row.GradeLevel != "" {
				if grade, err := parseGrade(row.GradeLevel); err != nil {
					out.Errors = append(out.Errors, "Tingkat kelas harus berupa angka 1–12.")
				} else {
					resolved[i].grade = grade
				}
			}
			if len(out.Errors) == 0 {
				var classIDs []uint64
				query := `SELECT c.id FROM classes c JOIN academic_years y ON y.id=c.academic_year_id JOIN majors m ON m.id=c.major_id WHERE c.title=? AND y.name=? AND (m.name=? OR m.code=?) AND c.status='active'`
				args := []any{row.ClassTitle, row.AcademicYear, row.Major, row.Major}
				if row.GradeLevel != "" {
					query += " AND c.grade_level=?"
					args = append(args, resolved[i].grade)
				}
				rows, err := q.QueryContext(ctx, query, args...)
				if err != nil {
					return preview, nil, err
				}
				for rows.Next() {
					var id uint64
					if err := rows.Scan(&id); err != nil {
						rows.Close()
						return preview, nil, err
					}
					classIDs = append(classIDs, id)
				}
				err = rows.Err()
				rows.Close()
				if err != nil {
					return preview, nil, err
				}
				if len(classIDs) == 0 {
					out.Errors = append(out.Errors, "Kelas aktif tidak ditemukan.")
				} else if len(classIDs) > 1 {
					out.Errors = append(out.Errors, "Identitas kelas cocok dengan lebih dari satu kelas; periksa nama kelas, tahun ajaran, dan jurusan.")
				} else {
					resolved[i].classID = classIDs[0]
				}
				if err := q.QueryRowContext(ctx, `SELECT u.id FROM users u JOIN student_profiles p ON p.user_id=u.id WHERE p.nis=? AND u.role='student' AND u.status='active' AND u.deleted_at IS NULL`, row.StudentNIS).Scan(&resolved[i].studentID); errors.Is(err, sql.ErrNoRows) {
					out.Errors = append(out.Errors, "Siswa aktif dengan NIS tersebut tidak ditemukan.")
				} else if err != nil {
					return preview, nil, err
				}
				if resolved[i].classID != 0 && resolved[i].studentID != 0 {
					key := fmt.Sprintf("%d:%d", resolved[i].classID, resolved[i].studentID)
					if previous, ok := seen[key]; ok {
						out.Errors = append(out.Errors, fmt.Sprintf("Siswa duplikat dengan baris %d.", previous))
					} else {
						seen[key] = out.Row
						var exists bool
						err := q.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM class_members WHERE class_id=? AND student_user_id=? AND status='active')", resolved[i].classID, resolved[i].studentID).Scan(&exists)
						if err != nil {
							return preview, nil, err
						}
						if exists {
							out.Errors = append(out.Errors, "Siswa sudah menjadi anggota aktif kelas tersebut.")
						}
					}
				}
			}
			resolved[i].row = row
		}
		if len(out.Errors) > 0 {
			preview.Valid = false
		}
		preview.Rows[i] = out
	}
	return preview, resolved, nil
}

func parseGrade(value string) (uint8, error) {
	grade, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || grade < 1 || grade > 12 || strings.TrimSpace(value) != strconv.Itoa(grade) {
		return 0, fmt.Errorf("invalid grade")
	}
	return uint8(grade), nil
}

func (s *Service) PreviewImport(ctx context.Context, in ImportRequest) (ImportPreview, error) {
	preview, _, err := validateImport(ctx, s.repository.db, in)
	return preview, err
}

func (s *Service) Import(ctx context.Context, actorID uint64, in ImportRequest) (map[string]int, error) {
	result := map[string]int{}
	err := s.repository.transact(ctx, func(q database.Querier) error {
		preview, rows, err := validateImport(ctx, q, in)
		if err != nil {
			return err
		}
		if !preview.Valid {
			return classImportValidationError{preview: preview}
		}
		switch in.Mode {
		case "classes":
			for _, item := range rows {
				_, err := q.ExecContext(ctx, `INSERT INTO classes (academic_year_id,education_level_id,major_id,grade_level,title,room,created_by) VALUES (?,?,?,?,?,?,?)`, item.yearID, item.levelID, item.majorID, item.grade, item.row.Title, nullableString(item.row.Room), actorID)
				if err != nil {
					return err
				}
				result["classes_created"]++
			}
		case "members":
			for _, item := range rows {
				_, err := q.ExecContext(ctx, `INSERT INTO class_members(class_id,student_user_id,joined_via) VALUES (?,?,'admin') ON DUPLICATE KEY UPDATE status='active',removed_at=NULL`, item.classID, item.studentID)
				if err != nil {
					return err
				}
				result["members_added"]++
			}
		}
		metadata, err := json.Marshal(map[string]any{
			"filename":  safeImportFilename(in.Filename),
			"mode":      in.Mode,
			"rows":      len(in.Rows),
			"succeeded": len(in.Rows),
			"failed":    0,
			"result":    result,
		})
		if err != nil {
			return err
		}
		_, err = q.ExecContext(ctx, `INSERT INTO audit_logs(actor_user_id,action,entity_type,metadata_json) VALUES (?,?,'import',?)`, actorID, in.Mode+"_imported", string(metadata))
		return err
	})
	return result, err
}

func (s *Service) recordImportFailure(ctx context.Context, actorID uint64, in ImportRequest) {
	if in.Mode != "classes" && in.Mode != "members" {
		return
	}
	metadata, err := json.Marshal(map[string]any{
		"filename":  safeImportFilename(in.Filename),
		"mode":      in.Mode,
		"rows":      len(in.Rows),
		"succeeded": 0,
		"failed":    len(in.Rows),
	})
	if err == nil {
		_, err = s.repository.db.ExecContext(ctx, `INSERT INTO audit_logs(actor_user_id,action,entity_type,metadata_json) VALUES (?,?,'import',?)`, actorID, in.Mode+"_import_failed", string(metadata))
	}
	if err != nil {
		log.Printf("record class import failure: %v", err)
	}
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (h *Handler) ImportPreview(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || claims.Role != "admin" {
		writeError(w, http.StatusForbidden, "Akses khusus admin.")
		return
	}
	var in ImportRequest
	if !classImportDecode(w, r, &in) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	preview, err := h.service.PreviewImport(ctx, in)
	if err != nil {
		classError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, preview)
}

func (h *Handler) Import(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || claims.Role != "admin" {
		writeError(w, http.StatusForbidden, "Akses khusus admin.")
		return
	}
	var in ImportRequest
	if !classImportDecode(w, r, &in) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	result, err := h.service.Import(ctx, claims.UserID, in)
	if err != nil {
		logCtx, logCancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer logCancel()
		h.service.recordImportFailure(logCtx, claims.UserID, in)
		var validation classImportValidationError
		if errors.As(err, &validation) {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": validation.Error(), "valid": false, "rows": validation.preview.Rows})
			return
		}
		classError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func classImportDecode(w http.ResponseWriter, r *http.Request, in any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 262144)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(in) != nil || !errors.Is(d.Decode(&struct{}{}), io.EOF) {
		writeError(w, http.StatusBadRequest, "Kirim satu objek JSON yang valid.")
		return false
	}
	return true
}

type importHistoryItem struct {
	ID        uint64 `json:"id"`
	Action    string `json:"action"`
	Status    string `json:"status"`
	Actor     string `json:"actor"`
	Filename  string `json:"filename"`
	Rows      int    `json:"rows"`
	Succeeded int    `json:"succeeded"`
	Failed    int    `json:"failed"`
	CreatedAt string `json:"created_at"`
}

func (h *Handler) ImportHistory(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || claims.Role != "admin" {
		writeError(w, http.StatusForbidden, "Akses khusus admin.")
		return
	}
	rows, err := h.service.repository.db.QueryContext(r.Context(), `SELECT a.id,a.action,COALESCE(u.full_name,''),COALESCE(JSON_UNQUOTE(JSON_EXTRACT(a.metadata_json,'$.filename')),''),COALESCE(CAST(JSON_UNQUOTE(JSON_EXTRACT(a.metadata_json,'$.rows')) AS UNSIGNED),0),COALESCE(CAST(JSON_UNQUOTE(JSON_EXTRACT(a.metadata_json,'$.succeeded')) AS UNSIGNED),0),COALESCE(CAST(JSON_UNQUOTE(JSON_EXTRACT(a.metadata_json,'$.failed')) AS UNSIGNED),0),DATE_FORMAT(a.created_at,'%Y-%m-%d %H:%i:%s') FROM audit_logs a LEFT JOIN users u ON u.id=a.actor_user_id WHERE a.entity_type='import' AND a.action IN ('classes_imported','members_imported','users_imported','classes_import_failed','members_import_failed','users_import_failed') ORDER BY a.created_at DESC,a.id DESC LIMIT 100`)
	if err != nil {
		log.Printf("class import history: %v", err)
		writeError(w, http.StatusInternalServerError, "Riwayat import belum dapat dimuat.")
		return
	}
	defer rows.Close()
	items := make([]importHistoryItem, 0)
	for rows.Next() {
		var item importHistoryItem
		if err := rows.Scan(&item.ID, &item.Action, &item.Actor, &item.Filename, &item.Rows, &item.Succeeded, &item.Failed, &item.CreatedAt); err != nil {
			log.Printf("class import history: %v", err)
			writeError(w, http.StatusInternalServerError, "Riwayat import belum dapat dimuat.")
			return
		}
		item.Status = "Berhasil"
		if strings.HasSuffix(item.Action, "_import_failed") {
			item.Status = "Gagal"
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		log.Printf("class import history: %v", err)
		writeError(w, http.StatusInternalServerError, "Riwayat import belum dapat dimuat.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}
