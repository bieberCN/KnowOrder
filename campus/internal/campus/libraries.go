package campus

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

type Library struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Scope      string    `json:"scope"`
	OwnerID    string    `json:"owner_id"`
	CourseID   string    `json:"course_id"`
	UpstreamID string    `json:"upstream_id"`
	CanManage  bool      `json:"can_manage"`
	CreatedAt  time.Time `json:"created_at"`
}

func (s *Server) getLibrary(ctx context.Context, id string) (Library, error) {
	var v Library
	err := s.DB.QueryRow(ctx, `SELECT id,name,scope,owner_id,COALESCE(course_id,''),upstream_id,created_at FROM campus_libraries WHERE id=$1`, id).Scan(&v.ID, &v.Name, &v.Scope, &v.OwnerID, &v.CourseID, &v.UpstreamID, &v.CreatedAt)
	if err == pgx.ErrNoRows {
		return v, notFound()
	}
	return v, err
}
func (s *Server) libraryAccess(ctx context.Context, l Library, user string) (read, write bool) {
	if l.Scope == "personal" {
		return l.OwnerID == user, l.OwnerID == user
	}
	c, err := s.getCourse(ctx, l.CourseID, user)
	if err != nil {
		return false, false
	}
	write = c.Active && s.canManageCourse(ctx, c, user)
	return s.canReadCourse(ctx, c, user), write
}
func (s *Server) listLibraries(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	course := strings.TrimSpace(r.URL.Query().Get("course_id"))
	var rows pgx.Rows
	var err error
	manage := true
	if course != "" {
		c, e := s.getCourse(r.Context(), course, a.ID)
		if e != nil {
			return e
		}
		if !s.canReadCourse(r.Context(), c, a.ID) {
			return notFound()
		}
		manage = s.canManageCourse(r.Context(), c, a.ID)
		rows, err = s.DB.Query(r.Context(), `SELECT id,name,scope,owner_id,COALESCE(course_id,''),upstream_id,created_at FROM campus_libraries WHERE scope='course' AND course_id=$1 ORDER BY created_at DESC`, course)
	} else {
		rows, err = s.DB.Query(r.Context(), `SELECT id,name,scope,owner_id,COALESCE(course_id,''),upstream_id,created_at FROM campus_libraries WHERE scope='personal' AND owner_id=$1 ORDER BY created_at DESC`, a.ID)
	}
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []Library{}
	for rows.Next() {
		var l Library
		if err = rows.Scan(&l.ID, &l.Name, &l.Scope, &l.OwnerID, &l.CourseID, &l.UpstreamID, &l.CreatedAt); err != nil {
			return err
		}
		l.CanManage = manage
		out = append(out, l)
	}
	success(w, out)
	return rows.Err()
}
func (s *Server) createLibrary(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	var in struct {
		Name     string `json:"name"`
		Scope    string `json:"scope"`
		CourseID string `json:"course_id"`
	}
	if err := readJSON(r, &in); err != nil {
		return err
	}
	if !required(in.Name, 100) {
		return bad("请填写知识库名称")
	}
	if in.Scope != "personal" && in.Scope != "course" {
		return bad("知识库类型无效")
	}
	var courseID any
	school := ""
	upstreamID := ""
	var err error
	if in.Scope == "course" {
		c, err := s.getCourse(r.Context(), in.CourseID, a.ID)
		if err != nil {
			return err
		}
		if !c.Active || !s.canManageCourse(r.Context(), c, a.ID) {
			return deny()
		}
		courseID = c.ID
		school = c.SchoolID
		// 幂等：课程资料库一课程一条，已有记录直接返回。
		var existing Library
		err = s.DB.QueryRow(r.Context(), `SELECT id,name,scope,owner_id,COALESCE(course_id,''),upstream_id,created_at FROM campus_libraries WHERE scope='course' AND course_id=$1 ORDER BY created_at ASC LIMIT 1`, c.ID).Scan(&existing.ID, &existing.Name, &existing.Scope, &existing.OwnerID, &existing.CourseID, &existing.UpstreamID, &existing.CreatedAt)
		if err == nil {
			existing.CanManage = true
			success(w, existing)
			return nil
		}
		if err != pgx.ErrNoRows {
			return err
		}
		// 课程资料直接落在原生课程空间库上：与学生经 campus_spaces 原生共享
		// 看到的是同一个 upstream 知识库，不再新建独立的 "campus-xxx" KB。
		sp, err := s.ensureSpaceUpstream(r.Context(), "course", c.ID, c.SchoolID, c.Name, a)
		if err != nil {
			return err
		}
		upstreamID = sp.UpstreamID
	} else if in.CourseID != "" {
		return bad("个人库不能绑定课程")
	}
	if upstreamID == "" {
		var upstream struct {
			Success bool `json:"success"`
			Data    struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		err := s.Engine.JSON(r.Context(), "POST", "/api/v1/knowledge-bases", map[string]any{"name": "campus-" + ID(), "description": "Managed campus library; access through campus authorization only.", "type": "document", "indexing_strategy": map[string]bool{"vector_enabled": false, "keyword_enabled": true, "wiki_enabled": false, "graph_enabled": false}}, &upstream)
		if err != nil {
			return err
		}
		if !upstream.Success || upstream.Data.ID == "" {
			return errors.New("knowledge engine did not create a library")
		}
		upstreamID = upstream.Data.ID
	}
	id := ID()
	if _, err = s.DB.Exec(r.Context(), `INSERT INTO campus_libraries(id,name,scope,owner_id,course_id,upstream_id) VALUES($1,$2,$3,$4,$5,$6)`, id, strings.TrimSpace(in.Name), in.Scope, a.ID, courseID, upstreamID); err != nil {
		// 课程库的上游是空间库（学生共享同一 KB），插入失败不能删除它；
		// 并发下唯一索引冲突说明另一请求已建好：重查并返回。
		if in.Scope == "course" {
			var again Library
			if e2 := s.DB.QueryRow(r.Context(), `SELECT id,name,scope,owner_id,COALESCE(course_id,''),upstream_id,created_at FROM campus_libraries WHERE scope='course' AND course_id=$1 ORDER BY created_at ASC LIMIT 1`, courseID).Scan(&again.ID, &again.Name, &again.Scope, &again.OwnerID, &again.CourseID, &again.UpstreamID, &again.CreatedAt); e2 == nil {
				again.CanManage = true
				success(w, again)
				return nil
			}
			return err
		}
		s.Engine.JSON(r.Context(), "DELETE", "/api/v1/knowledge-bases/"+upstreamID, nil, nil)
		return err
	}
	if err = s.auditEvent(r.Context(), a, "library.create", id, map[string]any{"school_id": school, "scope": in.Scope, "course_id": courseID, "upstream_id": upstreamID}); err != nil {
		return err
	}
	l, err := s.getLibrary(r.Context(), id)
	if err != nil {
		return err
	}
	l.CanManage = true
	success(w, l)
	return nil
}

type File struct {
	ID         string    `json:"id"`
	LibraryID  string    `json:"library_id"`
	UpstreamID string    `json:"-"`
	Name       string    `json:"name"`
	Size       int64     `json:"size"`
	Published  bool      `json:"published"`
	CreatedAt  time.Time `json:"created_at"`
}

func (s *Server) getFile(ctx context.Context, id string) (File, error) {
	var f File
	err := s.DB.QueryRow(ctx, `SELECT id,library_id,upstream_id,name,size,published,created_at FROM campus_files WHERE id=$1`, id).Scan(&f.ID, &f.LibraryID, &f.UpstreamID, &f.Name, &f.Size, &f.Published, &f.CreatedAt)
	if err == pgx.ErrNoRows {
		return f, notFound()
	}
	return f, err
}
func (s *Server) listFiles(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	l, err := s.getLibrary(r.Context(), r.PathValue("library"))
	if err != nil {
		return err
	}
	read, manage := s.libraryAccess(r.Context(), l, a.ID)
	if !read {
		return notFound()
	}
	rows, err := s.DB.Query(r.Context(), `SELECT id,library_id,upstream_id,name,size,published,created_at FROM campus_files WHERE library_id=$1 AND ($2 OR published) ORDER BY created_at DESC LIMIT 200`, l.ID, manage)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []File{}
	for rows.Next() {
		var f File
		if err = rows.Scan(&f.ID, &f.LibraryID, &f.UpstreamID, &f.Name, &f.Size, &f.Published, &f.CreatedAt); err != nil {
			return err
		}
		out = append(out, f)
	}
	l.CanManage = manage
	success(w, map[string]any{"library": l, "files": out})
	return rows.Err()
}
func AllowedDocument(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".pdf", ".doc", ".docx", ".ppt", ".pptx", ".md", ".txt", ".csv":
		return true
	}
	return false
}
func (s *Server) uploadFile(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	l, err := s.getLibrary(r.Context(), r.PathValue("library"))
	if err != nil {
		return err
	}
	_, manage := s.libraryAccess(r.Context(), l, a.ID)
	if !manage {
		return notFound()
	}
	r.Body = http.MaxBytesReader(w, r.Body, 51<<20)
	if err = r.ParseMultipartForm(1 << 20); err != nil {
		return bad("文件无法读取或超过 50 MB")
	}
	defer r.MultipartForm.RemoveAll()
	file, header, err := r.FormFile("file")
	if err != nil {
		return bad("请选择文件")
	}
	defer file.Close()
	name := filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	if !required(name, 200) || !AllowedDocument(name) || header.Size > 50<<20 {
		return bad("支持 50 MB 内的 PDF、Word、PPT、Markdown、文本和 CSV 文件")
	}
	reader, writer := io.Pipe()
	form := multipart.NewWriter(writer)
	go func() {
		part, e := form.CreateFormFile("file", name)
		if e == nil {
			_, e = io.Copy(part, file)
		}
		if e == nil {
			e = form.Close()
		}
		writer.CloseWithError(e)
	}()
	defer reader.Close()
	resp, err := s.Engine.Stream(r.Context(), "POST", "/api/v1/knowledge-bases/"+l.UpstreamID+"/knowledge/file", reader, form.FormDataContentType())
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var result struct {
		Success bool `json:"success"`
		Data    struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		return err
	}
	if !result.Success || result.Data.ID == "" {
		return errors.New("knowledge engine did not accept the file")
	}
	id := ID()
	if _, err = s.DB.Exec(r.Context(), `INSERT INTO campus_files(id,library_id,upstream_id,name,size,created_by) VALUES($1,$2,$3,$4,$5,$6)`, id, l.ID, result.Data.ID, name, header.Size, a.ID); err != nil {
		s.Engine.JSON(r.Context(), "DELETE", "/api/v1/knowledge/"+result.Data.ID, nil, nil)
		return err
	}
	if err = s.auditEvent(r.Context(), a, "file.upload", id, map[string]string{"library_id": l.ID}); err != nil {
		return err
	}
	f, err := s.getFile(r.Context(), id)
	if err != nil {
		return err
	}
	success(w, f)
	return nil
}
func (s *Server) publishFile(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	f, err := s.getFile(r.Context(), r.PathValue("file"))
	if err != nil {
		return err
	}
	l, err := s.getLibrary(r.Context(), f.LibraryID)
	if err != nil {
		return err
	}
	_, manage := s.libraryAccess(r.Context(), l, a.ID)
	if !manage {
		return notFound()
	}
	if l.Scope != "course" {
		return bad("个人知识库不能发布到其他成员")
	}
	var in struct {
		Published bool `json:"published"`
	}
	if err = readJSON(r, &in); err != nil {
		return err
	}
	if _, err = s.DB.Exec(r.Context(), `UPDATE campus_files SET published=$1 WHERE id=$2`, in.Published, f.ID); err != nil {
		return err
	}
	if err = s.auditEvent(r.Context(), a, "file.publish", f.ID, map[string]any{"course_id": l.CourseID, "published": in.Published}); err != nil {
		return err
	}
	success(w, map[string]bool{"published": in.Published})
	return nil
}
func (s *Server) downloadFile(w http.ResponseWriter, r *http.Request) error {
	a := actor(r)
	f, err := s.getFile(r.Context(), r.PathValue("file"))
	if err != nil {
		return err
	}
	l, err := s.getLibrary(r.Context(), f.LibraryID)
	if err != nil {
		return err
	}
	read, manage := s.libraryAccess(r.Context(), l, a.ID)
	if !read || (!manage && !f.Published) {
		return notFound()
	}
	resp, err := s.Engine.Stream(r.Context(), "GET", "/api/v1/knowledge/"+f.UpstreamID+"/download", nil, "")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": f.Name}))
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, err = io.Copy(w, resp.Body)
	return err
}
