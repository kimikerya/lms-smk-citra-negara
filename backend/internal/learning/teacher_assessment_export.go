package learning

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"time"
)

func teacherAssessmentExportParams(r *http.Request) (TeacherAssessmentExportFilter, error) {
	var f TeacherAssessmentExportFilter
	var err error
	if f.AssessmentID, err = strconv.ParseUint(r.URL.Query().Get("assessment_id"), 10, 64); err != nil || f.AssessmentID == 0 {
		return f, invalid("assessment_id tidak valid")
	}
	if raw := r.URL.Query().Get("class_id"); raw != "" {
		f.ClassID, err = strconv.ParseUint(raw, 10, 64)
		if err != nil || f.ClassID == 0 {
			return f, invalid("class_id tidak valid")
		}
	}
	return f, nil
}

func (s *Service) TeacherAssessmentExport(ctx context.Context, a Actor, f TeacherAssessmentExportFilter) ([]TeacherAssessmentExportRow, string, string, string, error) {
	if a.Role != "teacher" {
		return nil, "", "", "", forbidden
	}
	var owner uint64
	var subjectID uint64
	var title string
	if err := s.repository.q.QueryRowContext(ctx, `SELECT teacher_user_id,subject_id,title FROM assessments WHERE id=? AND deleted_at IS NULL`, f.AssessmentID).Scan(&owner, &subjectID, &title); err != nil {
		if err == sql.ErrNoRows {
			return nil, "", "", "", notFound
		}
		return nil, "", "", "", err
	}
	if owner != a.ID {
		return nil, "", "", "", forbidden
	}
	classWhere := ""
	if f.ClassID != 0 {
		classWhere = " AND t.class_id=?"
	}
	var classNames, subjectName string
	if err := s.repository.q.QueryRowContext(ctx, `SELECT GROUP_CONCAT(DISTINCT c.title ORDER BY c.title SEPARATOR ', '),s.name FROM assessment_targets t JOIN classes c ON c.id=t.class_id JOIN subjects s ON s.id=? WHERE t.assessment_id=?`+func() string {
		if f.ClassID != 0 {
			return " AND t.class_id=" + strconv.FormatUint(f.ClassID, 10)
		}
		return ""
	}(), subjectID, f.AssessmentID).Scan(&classNames, &subjectName); err != nil {
		return nil, "", "", "", err
	}
	query := `SELECT u.full_name,COALESCE(sp.nis,u.login_id),c.title,?, ?,
		COALESCE(aa.status,'not_started'),aa.started_at,aa.submitted_at,aa.final_score,aa.graded_at,aa.result_released_at
		FROM assessment_targets t JOIN classes c ON c.id=t.class_id JOIN class_members cm ON cm.class_id=c.id AND cm.status='active'
		JOIN users u ON u.id=cm.student_user_id AND u.deleted_at IS NULL LEFT JOIN student_profiles sp ON sp.user_id=u.id
		LEFT JOIN assessment_attempts aa ON aa.assessment_id=t.assessment_id AND aa.class_id=t.class_id AND aa.student_user_id=cm.student_user_id
		WHERE t.assessment_id=?` + classWhere + ` ORDER BY c.title,u.full_name`
	queryArgs := []any{subjectName, title, f.AssessmentID}
	if f.ClassID != 0 {
		queryArgs = append(queryArgs, f.ClassID)
	}
	rows, err := s.repository.q.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, "", "", "", err
	}
	defer rows.Close()
	out := []TeacherAssessmentExportRow{}
	for rows.Next() {
		v := TeacherAssessmentExportRow{}
		var status string
		if err := rows.Scan(&v.StudentName, &v.NIS, &v.ClassName, &v.SubjectName, &v.AssessmentTitle, &status, &v.StartedAt, &v.SubmittedAt, &v.Score, &v.GradedAt, &v.ReleasedAt); err != nil {
			return nil, "", "", "", err
		}
		v.Status = status
		out = append(out, v)
	}
	return out, classNames, subjectName, title, rows.Err()
}

func teacherAssessmentWorkbook(rows []TeacherAssessmentExportRow, classNames, subjectName, title string) ([]byte, error) {
	if len(rows) > 0 {
		if classNames == "" {
			classNames = rows[0].ClassName
		}
		if subjectName == "" {
			subjectName = rows[0].SubjectName
		}
		if title == "" {
			title = rows[0].AssessmentTitle
		}
	}
	info := [][]any{{"Keterangan", "Nilai"}, {"Kelas", classNames}, {"Mata pelajaran", subjectName}, {"Asesmen", title}}
	detail := [][]any{{"Nama siswa", "NIS / ID", "Kelas", "Mata pelajaran", "Asesmen", "Status pengerjaan", "Mulai", "Dikumpulkan", "Nilai", "Status penilaian", "Nilai dirilis"}}
	for _, v := range rows {
		status := "Belum mengerjakan"
		if v.Status != "not_started" {
			status = v.Status
		}
		grading := "Belum dinilai"
		if v.GradedAt != nil {
			grading = "Sudah dinilai"
		}
		released := "Belum"
		if v.ReleasedAt != nil {
			released = "Ya"
		}
		var score any = "—"
		if v.Score != nil {
			score = *v.Score
		}
		detail = append(detail, []any{v.StudentName, v.NIS, v.ClassName, v.SubjectName, v.AssessmentTitle, status, timeValue(v.StartedAt), timeValue(v.SubmittedAt), score, grading, released})
	}
	return makeWorkbook([]workbookSheet{{"Keterangan", info}, {"Rincian asesmen", detail}})
}

func teacherAssessmentFilename(classNames, subjectName, title string) string {
	return "rekap-nilai_" + exportFilenamePart(classNames) + "_" + exportFilenamePart(subjectName) + "_" + exportFilenamePart(title) + ".xlsx"
}

func timeValue(t *time.Time) string {
	if t == nil {
		return "—"
	}
	return t.In(schoolZone).Format("2006-01-02 15:04")
}

func (h *Handler) TeacherAssessmentExport(w http.ResponseWriter, r *http.Request) {
	f, err := teacherAssessmentExportParams(r)
	if err != nil {
		respondError(w, err)
		return
	}
	rows, classes, subject, title, err := h.service.TeacherAssessmentExport(r.Context(), actor(r), f)
	if err != nil {
		respondError(w, err)
		return
	}
	data, err := teacherAssessmentWorkbook(rows, classes, subject, title)
	if err != nil {
		respondError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="`+teacherAssessmentFilename(classes, subject, title)+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Write(data)
}
