package campus

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"
)

// StudentRecord represents a student record from the Excel file
type StudentRecord struct {
	Row       int    `json:"row"`
	StudentNo string `json:"student_no"`
	Name      string `json:"name"`
	Class     string `json:"class"`
}

// ImportError represents an error that occurred during import
type ImportError struct {
	Row       int    `json:"row"`
	StudentNo string `json:"student_no"`
	Name      string `json:"name"`
	Message   string `json:"message"`
}

// ImportResult represents the result of a bulk import operation
type ImportResult struct {
	Total      int           `json:"total"`
	Success    int           `json:"success"`
	Failed     int           `json:"failed"`
	Errors     []ImportError `json:"errors"`
	CreatedIDs []string      `json:"created_ids,omitempty"`
}

var studentNoRegex = regexp.MustCompile(`^\d{10,12}$`)

// validateStudentNo checks if the student number format is valid
func validateStudentNo(studentNo string) bool {
	return studentNoRegex.MatchString(studentNo)
}

// parseStudentExcel parses an Excel file and extracts student records
func parseStudentExcel(file io.Reader) ([]StudentRecord, error) {
	f, err := excelize.OpenReader(file)
	if err != nil {
		return nil, fmt.Errorf("无法打开Excel文件: %v", err)
	}
	defer f.Close()

	// Get the first sheet
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("Excel文件中没有工作表")
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("无法读取工作表数据: %v", err)
	}

	if len(rows) < 2 {
		return nil, fmt.Errorf("Excel文件中没有数据行")
	}

	// Find column indices (支持中文列名)
	// Expected columns: 序号, 班级, 姓名, 学号
	header := rows[0]
	var classCol, nameCol, studentNoCol int = -1, -1, -1

	for i, cell := range header {
		cell = strings.TrimSpace(cell)
		if strings.Contains(cell, "班级") {
			classCol = i
		} else if strings.Contains(cell, "姓名") {
			nameCol = i
		} else if strings.Contains(cell, "学号") {
			studentNoCol = i
		}
	}

	if classCol == -1 || nameCol == -1 || studentNoCol == -1 {
		return nil, fmt.Errorf("Excel文件缺少必需的列（班级、姓名、学号）")
	}

	var records []StudentRecord
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if len(row) == 0 {
			continue
		}

		// Extract values safely
		var class, name, studentNo string
		if classCol < len(row) {
			class = strings.TrimSpace(row[classCol])
		}
		if nameCol < len(row) {
			name = strings.TrimSpace(row[nameCol])
		}
		if studentNoCol < len(row) {
			studentNo = strings.TrimSpace(row[studentNoCol])
		}

		// Skip empty rows
		if name == "" && studentNo == "" {
			continue
		}

		records = append(records, StudentRecord{
			Row:       i + 1, // Excel row number (1-based, +1 for header)
			StudentNo: studentNo,
			Name:      name,
			Class:     class,
		})
	}

	return records, nil
}

// createUserInWeknora creates a user account in the main weknora system
func (s *Server) createUserInWeknora(ctx context.Context, studentNo, name string) (string, error) {
	// Prepare registration request
	payload := map[string]string{
		"username": studentNo,
		"email":    fmt.Sprintf("%s@student.local", studentNo), // Generate email
		"password": "123456",                                   // Default password
	}

	var response struct {
		Success bool   `json:"success"`
		Token   string `json:"token,omitempty"`
		Message string `json:"message,omitempty"`
		Data    struct {
			User struct {
				ID       string `json:"id"`
				Username string `json:"username"`
				Email    string `json:"email"`
			} `json:"user"`
		} `json:"data,omitempty"`
	}

	// Try to create user via admin endpoint
	err := s.Engine.JSON(ctx, "POST", "/api/v1/admin/users", payload, &response)
	if err != nil {
		// If admin endpoint fails, try regular registration
		err = s.Engine.JSON(ctx, "POST", "/api/v1/auth/register", payload, &response)
		if err != nil {
			return "", fmt.Errorf("创建用户失败: %v", err)
		}
	}

	if !response.Success {
		return "", fmt.Errorf("创建用户失败: %s", response.Message)
	}

	userID := response.Data.User.ID
	if userID == "" {
		return "", fmt.Errorf("创建用户成功但未返回用户ID")
	}

	return userID, nil
}

// importStudents handles the bulk import of students from an Excel file
func (s *Server) importStudents(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	schoolID := s.schoolFromRequest(r)

	if schoolID == "" {
		return bad("请指定学校ID")
	}

	// Check if user is academic admin
	if !s.isAcademic(r.Context(), schoolID, a.ID) {
		return deny()
	}

	// Get class_id from form (optional)
	classID := strings.TrimSpace(r.FormValue("class_id"))

	// Parse multipart form
	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10 MB max
		return bad("无法解析上传的文件")
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		return bad("请上传Excel文件")
	}
	defer file.Close()

	// Read file content
	fileContent, err := io.ReadAll(file)
	if err != nil {
		return bad("无法读取文件内容")
	}

	// Parse Excel file
	records, err := parseStudentExcel(bytes.NewReader(fileContent))
	if err != nil {
		return bad(err.Error())
	}

	if len(records) == 0 {
		return bad("Excel文件中没有有效的学生数据")
	}

	// Process each record
	result := ImportResult{
		Total:   len(records),
		Success: 0,
		Failed:  0,
		Errors:  []ImportError{},
	}

	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		return err
	}
	defer tx.Rollback(r.Context())

	for _, record := range records {
		if err := s.importSingleStudent(r.Context(), tx, schoolID, classID, record, &result); err != nil {
			// Log error but continue with other records
			result.Failed++
			result.Errors = append(result.Errors, ImportError{
				Row:       record.Row,
				StudentNo: record.StudentNo,
				Name:      record.Name,
				Message:   err.Error(),
			})
		} else {
			result.Success++
		}
	}

	if err := tx.Commit(r.Context()); err != nil {
		return err
	}

	// Audit log
	if err := s.auditEvent(r.Context(), a, "students.import", schoolID, map[string]any{
		"school_id": schoolID,
		"class_id":  classID,
		"total":     result.Total,
		"success":   result.Success,
		"failed":    result.Failed,
	}); err != nil {
		// Log but don't fail the request
		fmt.Printf("audit log failed: %v\n", err)
	}

	success(w, result)
	return nil
}

// importSingleStudent processes a single student record
func (s *Server) importSingleStudent(ctx context.Context, tx pgx.Tx, schoolID, classID string, record StudentRecord, result *ImportResult) error {
	// Validate required fields
	if record.StudentNo == "" {
		return fmt.Errorf("学号不能为空")
	}
	if record.Name == "" {
		return fmt.Errorf("姓名不能为空")
	}

	// Validate student number format
	if !validateStudentNo(record.StudentNo) {
		return fmt.Errorf("学号格式不正确（应为10-12位数字）")
	}

	// Check if student already exists in this school
	var existingUserID string
	err := tx.QueryRow(ctx,
		`SELECT user_id FROM campus_profiles WHERE school_id=$1 AND student_no=$2`,
		schoolID, record.StudentNo,
	).Scan(&existingUserID)

	if err == nil {
		// Student already exists, skip
		return fmt.Errorf("学号已存在")
	} else if err != pgx.ErrNoRows {
		return fmt.Errorf("检查学号时出错: %v", err)
	}

	// Create user in weknora system
	userID, err := s.createUserInWeknora(ctx, record.StudentNo, record.Name)
	if err != nil {
		// Check if it's a "user already exists" error
		if strings.Contains(err.Error(), "already exists") || strings.Contains(err.Error(), "已存在") {
			// Try to find the user by student number (username)
			userID, err = s.findUserByUsername(ctx, record.StudentNo)
			if err != nil {
				return fmt.Errorf("用户已存在但无法获取ID: %v", err)
			}
		} else {
			return err
		}
	}

	// Insert into campus_users (will be synced on first login, but we can pre-populate)
	_, err = tx.Exec(ctx,
		`INSERT INTO campus_users(id, email, name) VALUES($1, $2, $3)
		 ON CONFLICT(id) DO UPDATE SET name=EXCLUDED.name`,
		userID,
		fmt.Sprintf("%s@student.local", record.StudentNo),
		record.Name,
	)
	if err != nil {
		return fmt.Errorf("创建校园用户记录失败: %v", err)
	}

	// Create campus profile
	_, err = tx.Exec(ctx,
		`INSERT INTO campus_profiles(school_id, user_id, student_no, class_id)
		 VALUES($1, $2, $3, $4)
		 ON CONFLICT(school_id, user_id) DO UPDATE SET student_no=EXCLUDED.student_no, class_id=EXCLUDED.class_id`,
		schoolID, userID, record.StudentNo, func() any {
			if classID != "" {
				return classID
			}
			return nil
		}(),
	)
	if err != nil {
		return fmt.Errorf("创建学生档案失败: %v", err)
	}

	// Grant student role
	_, err = tx.Exec(ctx,
		`INSERT INTO campus_roles(school_id, user_id, role, created_by)
		 VALUES($1, $2, 'student', $3)
		 ON CONFLICT(school_id, user_id, role) DO NOTHING`,
		schoolID, userID, userID,
	)
	if err != nil {
		return fmt.Errorf("分配学生角色失败: %v", err)
	}

	return nil
}

// findUserByUsername queries the weknora system to find a user by username
func (s *Server) findUserByUsername(ctx context.Context, username string) (string, error) {
	var response struct {
		Success bool   `json:"success"`
		Message string `json:"message,omitempty"`
		Data    struct {
			User struct {
				ID       string `json:"id"`
				Username string `json:"username"`
			} `json:"user"`
		} `json:"data,omitempty"`
	}

	// Try to query user by username
	err := s.Engine.JSON(ctx, "GET", fmt.Sprintf("/api/v1/users?username=%s", username), nil, &response)
	if err != nil {
		return "", err
	}

	if !response.Success || response.Data.User.ID == "" {
		return "", fmt.Errorf("找不到用户")
	}

	return response.Data.User.ID, nil
}
