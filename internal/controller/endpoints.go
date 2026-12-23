package controller

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/aldi-ardyansah/wargareport-backend/internal/service"
	"github.com/aldi-ardyansah/wargareport-backend/pkg/a2id"
	"github.com/gin-gonic/gin"
)

type registerRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=255"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}
type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func ok(c *gin.Context, data any) { c.JSON(http.StatusOK, gin.H{"success": true, "data": data}) }
func fail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"success": false, "message": message})
}
func userID(c *gin.Context) int { id, _ := strconv.Atoi(c.GetString("user_id")); return id }
func pathID(c *gin.Context) (int, bool) {
	id, e := strconv.Atoi(c.Param("id"))
	return id, e == nil && id > 0
}
func body(c *gin.Context) (map[string]any, bool) {
	var v map[string]any
	if c.ShouldBindJSON(&v) != nil || v == nil {
		return nil, false
	}
	return v, true
}
func (ctrl *Controller) query(c *gin.Context, sql string, args ...any) {
	rows, err := ctrl.Service.Query(c.Request.Context(), sql, args...)
	if err != nil {
		log.Printf("query error: %v", err)
		fail(c, 500, "Failed to retrieve data")
		return
	}
	ok(c, rows)
}
func (ctrl *Controller) exec(c *gin.Context, sql string, args ...any) {
	if err := ctrl.Service.Exec(c.Request.Context(), sql, args...); err != nil {
		log.Printf("exec error: %v", err)
		fail(c, 500, "Failed to update data")
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Operation successful"})
}

func (ctrl *Controller) Register(c *gin.Context) {
	var req registerRequest
	if c.ShouldBindJSON(&req) != nil {
		fail(c, 400, "Invalid request body")
		return
	}
	err := ctrl.Service.Register(c, req.Name, req.Email, req.Password)
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		fail(c, 400, "Name, valid email, and password of at least 8 characters are required")
	case errors.Is(err, service.ErrEmailExists):
		fail(c, 409, "Email already registered")
	case err != nil:
		log.Printf("register: %v", err)
		fail(c, 500, "Failed to register user")
	default:
		c.JSON(201, gin.H{"success": true, "message": "User registered successfully"})
	}
}
func (ctrl *Controller) Login(c *gin.Context) {
	var req loginRequest
	if c.ShouldBindJSON(&req) != nil {
		fail(c, 400, "Invalid request body")
		return
	}
	result, err := ctrl.Service.Login(c, req.Email, req.Password)
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		fail(c, 400, "Valid email and password are required")
	case errors.Is(err, service.ErrLoginFailed):
		fail(c, 401, "Invalid email or password")
	case err != nil:
		log.Printf("login: %v", err)
		fail(c, 500, "Failed to login")
	default:
		c.JSON(200, gin.H{"success": true, "message": "Login successful", "data": gin.H{"access_token": result.AccessToken, "token_type": result.TokenType, "expires_in": result.ExpiresIn, "user": gin.H{"id": result.UserID, "email": result.Email, "role": result.Role}}})
	}
}
func (ctrl *Controller) Logout(c *gin.Context) {
	if err := ctrl.Service.Logout(c, c.GetString("token")); err != nil {
		fail(c, 500, "Failed to logout")
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Logout successful"})
}

// Public community report endpoints.
func (ctrl *Controller) GetRecentReports(c *gin.Context) {
	ctrl.query(c, `SELECT r.id,r.reference,r.title,r.description,r.district,r.place,r.address,r.anonymous,r.status::text AS status,r.priority,r.created_at,cat.name AS category,ag.name AS agency,COALESCE((SELECT COUNT(*) FROM report_upvotes u WHERE u.report_id=r.id),0) AS upvotes FROM reports r LEFT JOIN categories cat ON cat.id=r.category_id LEFT JOIN agencies ag ON ag.id=r.agency_id ORDER BY r.created_at DESC LIMIT 10`)
}
func (ctrl *Controller) GetReports(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit
	search := strings.TrimSpace(c.Query("search"))
	status := strings.TrimSpace(c.Query("status"))
	ctrl.query(c, `SELECT r.id,r.reference,r.title,r.description,r.district,r.place,r.anonymous,r.status::text AS status,r.priority,r.created_at,cat.name AS category,ag.name AS agency,COALESCE((SELECT COUNT(*) FROM report_upvotes u WHERE u.report_id=r.id),0) AS upvotes FROM reports r LEFT JOIN categories cat ON cat.id=r.category_id LEFT JOIN agencies ag ON ag.id=r.agency_id WHERE ($1='' OR r.title ILIKE '%'||$1||'%' OR r.description ILIKE '%'||$1||'%' OR r.reference ILIKE '%'||$1||'%') AND ($2='' OR r.status::text=$2) ORDER BY r.created_at DESC LIMIT $3 OFFSET $4`, search, status, limit, offset)
}
func (ctrl *Controller) GetReportByReference(c *gin.Context) {
	ref := c.Param("reference")
	rows, err := ctrl.Service.Query(c, `SELECT r.*,r.status::text AS status_text,cat.name AS category,ag.name AS agency,COALESCE((SELECT json_agg(a) FROM report_attachments a WHERE a.report_id=r.id),'[]'::json) AS attachments,COALESCE((SELECT json_agg(h ORDER BY h.created_at) FROM activity_history h WHERE h.report_id=r.id),'[]'::json) AS activity_history,COALESCE((SELECT COUNT(*) FROM report_upvotes u WHERE u.report_id=r.id),0) AS upvotes FROM reports r LEFT JOIN categories cat ON cat.id=r.category_id LEFT JOIN agencies ag ON ag.id=r.agency_id WHERE r.reference=$1`, ref)
	if err != nil {
		fail(c, 500, "Failed to retrieve report")
		return
	}
	if len(rows) == 0 {
		fail(c, 404, "Report not found")
		return
	}
	ok(c, rows[0])
}
func (ctrl *Controller) GetCategories(c *gin.Context) {
	ctrl.query(c, `SELECT id,agency_id,name,description,created_at,updated_at FROM categories ORDER BY name`)
}

func (ctrl *Controller) CreateReport(c *gin.Context) {
	var req struct {
		CategoryID        *int             `json:"category_id" binding:"omitempty,gt=0"`
		Title             string           `json:"title" binding:"required,min=3,max=255"`
		Description       string           `json:"description" binding:"required,min=5"`
		District          *string          `json:"district" binding:"omitempty,max=255"`
		Place             *string          `json:"place" binding:"omitempty,max=255"`
		Address           *string          `json:"address" binding:"omitempty,max=500"`
		Anonymous         bool             `json:"anonymous"`
		NotificationEmail bool             `json:"notification_email"`
		NotificationSMS   bool             `json:"notification_sms"`
		Priority          *string          `json:"priority" binding:"omitempty,oneof=Low Medium High Urgent"`
		SLAHours          *int             `json:"sla_hours" binding:"omitempty,gt=0"`
		Attachments       []map[string]any `json:"attachments"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "Invalid report data: title, description, priority, or SLA value")
		return
	}
	uid := userID(c)
	if uid == 0 {
		fail(c, 401, "Invalid user session")
		return
	}
	data := map[string]any{"category_id": req.CategoryID, "title": req.Title, "description": req.Description, "district": req.District, "place": req.Place, "address": req.Address, "anonymous": req.Anonymous, "notification_email": req.NotificationEmail, "notification_sms": req.NotificationSMS, "priority": req.Priority, "sla_hours": req.SLAHours, "attachments": toAny(req.Attachments)}
	ref, err := ctrl.Service.CreateReport(c, uid, data)
	if err != nil {
		log.Printf("create report: %v", err)
		fail(c, 500, "Failed to create report")
		return
	}
	c.JSON(201, gin.H{"success": true, "message": "Report submitted successfully", "data": gin.H{"reference": ref}})
}
func toAny(v []map[string]any) []any {
	out := make([]any, len(v))
	for i := range v {
		out[i] = v[i]
	}
	return out
}
func oneOf(v string, choices ...string) bool {
	for _, x := range choices {
		if v == x {
			return true
		}
	}
	return false
}

func (ctrl *Controller) GetUserNotifications(c *gin.Context) {
	ctrl.query(c, `SELECT n.id,n.report_id,n.type,n.is_read,n.created_at,r.reference,r.title FROM notifications n LEFT JOIN reports r ON r.id=n.report_id JOIN users u ON u.credential_id=n.recipient_id WHERE u.id=$1 ORDER BY n.created_at DESC`, userID(c))
}
func (ctrl *Controller) GetUserReports(c *gin.Context) {
	ctrl.query(c, `SELECT r.id,r.reference,r.title,r.description,r.status::text AS status,r.priority,r.created_at,r.updated_at,cat.name AS category FROM reports r LEFT JOIN categories cat ON cat.id=r.category_id WHERE r.user_id=$1 ORDER BY r.created_at DESC`, userID(c))
}
func (ctrl *Controller) GetUserProfile(c *gin.Context) {
	rows, err := ctrl.Service.Query(c, `SELECT u.id,u.name,u.phone,u.nik,u.profile_image,c.email,COALESCE(us.email_status_transitions, TRUE) AS email_status_transitions,
COALESCE(us.urgent_sms_alerts, FALSE) AS urgent_sms_alerts,
COALESCE(us.weekly_ward_resolution_digest, FALSE) AS weekly_ward_resolution_digest FROM users u JOIN credentials c ON c.id=u.credential_id LEFT JOIN user_settings us ON us.user_id=u.id WHERE u.id=$1`, userID(c))
	if err != nil {
		fail(c, 500, "Failed to retrieve profile")
		return
	}
	if len(rows) == 0 {
		fail(c, 404, "User not found")
		return
	}
	ok(c, rows[0])
}
func (ctrl *Controller) UpdateUserProfile(c *gin.Context) {
	var req struct {
		Name                       *string `json:"name" binding:"omitempty,min=2,max=255"`
		Phone                      *string `json:"phone" binding:"omitempty,max=50"`
		NIK                        *string `json:"nik" binding:"omitempty,max=50"`
		ProfileImage               *string `json:"profile_image" binding:"omitempty,max=500"`
		EmailStatusTransitions     *bool   `json:"email_status_transitions"`
		UrgentSMSAlerts            *bool   `json:"urgent_sms_alerts"`
		WeeklyWardResolutionDigest *bool   `json:"weekly_ward_resolution_digest"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "Invalid profile data")
		return
	}

	_, err := ctrl.Service.Query(c, `
		UPDATE users
		SET name=COALESCE($1,name),
		    phone=COALESCE($2,phone),
		    nik=COALESCE($3,nik),
		    profile_image=COALESCE($4,profile_image),
		    updated_at=NOW()
		WHERE id=$5
		RETURNING id
	`, req.Name, req.Phone, req.NIK, req.ProfileImage, userID(c))
	if err != nil {
		log.Printf("update profile: %v", err)
		fail(c, 500, "Failed to update profile")
		return
	}

	_, err = ctrl.Service.Query(c, `
		INSERT INTO user_settings (
			user_id, email_status_transitions,
			urgent_sms_alerts, weekly_ward_resolution_digest
		)
		VALUES ($1, COALESCE($2, TRUE), COALESCE($3, FALSE), COALESCE($4, FALSE))
		ON CONFLICT (user_id) DO UPDATE SET
			email_status_transitions = COALESCE($2, user_settings.email_status_transitions),
			urgent_sms_alerts = COALESCE($3, user_settings.urgent_sms_alerts),
			weekly_ward_resolution_digest = COALESCE($4, user_settings.weekly_ward_resolution_digest),
			updated_at = NOW()
		RETURNING id
	`, userID(c), req.EmailStatusTransitions, req.UrgentSMSAlerts, req.WeeklyWardResolutionDigest)
	if err != nil {
		log.Printf("update profile alerts: %v", err)
		fail(c, 500, "Failed to update profile alerts")
		return
	}

	c.JSON(200, gin.H{"success": true, "message": "Profile updated successfully"})
}
func (ctrl *Controller) UpdatePassword(c *gin.Context) {
	var req struct {
		CurrentPassword string `json:"current_password" binding:"required"`
		NewPassword     string `json:"new_password" binding:"required,min=8"`
	}
	if c.ShouldBindJSON(&req) != nil {
		fail(c, 400, "Current password and new password of at least 8 characters are required")
		return
	}
	rows, err := ctrl.Service.Query(c, `SELECT c.id,c.password FROM credentials c LEFT JOIN users u ON u.credential_id=c.id LEFT JOIN officers o ON o.credential_id=c.id LEFT JOIN admins a ON a.credential_id=c.id WHERE COALESCE(u.id::text,o.id::text,a.id::text,c.id::text)=$1 AND c.role::text=$2`, c.GetString("user_id"), c.GetString("role"))
	if err != nil || len(rows) == 0 {
		fail(c, 500, "Failed to verify account")
		return
	}
	hash, okHash := rows[0]["password"].(string)
	if !okHash || a2id.NewRecommendedHashConfig().ComparePwd(hash, req.CurrentPassword) != nil {
		fail(c, 401, "Current password is incorrect")
		return
	}
	newHash := a2id.NewRecommendedHashConfig().GenHash(req.NewPassword)
	ctrl.exec(c, `UPDATE credentials SET password=$1,updated_at=NOW() WHERE id=$2`, newHash, rows[0]["id"])
}

func (ctrl *Controller) GetEscalationReports(c *gin.Context) {
	ctrl.query(c, `SELECT r.id,r.reference,r.title,r.description,r.status::text AS status,r.priority,r.due_at,r.created_at,cat.name AS category,ag.name AS agency,o.name AS officer FROM reports r LEFT JOIN categories cat ON cat.id=r.category_id LEFT JOIN agencies ag ON ag.id=r.agency_id LEFT JOIN officers o ON o.id=r.officer_id ORDER BY CASE WHEN r.due_at<NOW() THEN 0 ELSE 1 END,r.created_at ASC`)
}
func (ctrl *Controller) UpdateReport(c *gin.Context) {
	id, valid := pathID(c)
	if !valid {
		fail(c, 400, "Invalid report ID")
		return
	}

	var req struct {
		Status          string  `json:"status" binding:"required"`
		Note            string  `json:"note" binding:"omitempty,max=1000"`
		Priority        *string `json:"priority" binding:"omitempty,oneof=Low Medium High Urgent"`
		OfficerID       *int    `json:"officer_id" binding:"omitempty,gt=0"`
		RejectionReason *string `json:"rejection_reason" binding:"omitempty,max=1000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "Invalid report update data")
		return
	}

	if !oneOf(req.Status, "Submitted", "Received", "In review", "Assigned", "Awaiting your info", "Resolved", "Closed") {
		fail(c, 400, "Invalid report status")
		return
	}

	role := c.GetString("role")
	actorID := userID(c)
	var rows []map[string]any
	var err error

	if role == "officer" {
		if req.Status != "Assigned" && req.Status != "Resolved" {
			fail(c, 403, "Officer can only update reports to Assigned or Resolved")
			return
		}
		// Officers can update only reports assigned to their own officer account.
		rows, err = ctrl.Service.Query(c, `
			UPDATE reports
			SET status=$1::report_status,
			    updated_at=NOW()
			WHERE id=$2 AND officer_id=$3
			RETURNING status::text AS status, user_id
		`, req.Status, id, actorID)
	} else if role == "admin" {
		rows, err = ctrl.Service.Query(c, `
			UPDATE reports
			SET status=$1::report_status,
			    priority=COALESCE($2,priority),
			    officer_id=COALESCE($3,officer_id),
			    rejection_reason=COALESCE($4,rejection_reason),
			    updated_at=NOW()
			WHERE id=$5
			RETURNING status::text AS status, user_id
		`, req.Status, req.Priority, req.OfficerID, req.RejectionReason, id)
	} else {
		fail(c, 403, "Forbidden")
		return
	}

	if err != nil {
		log.Printf("update report: %v", err)
		fail(c, 500, "Failed to update report")
		return
	}
	if len(rows) == 0 {
		if role == "officer" {
			fail(c, 403, "Report is not assigned to this officer")
		} else {
			fail(c, 404, "Report not found")
		}
		return
	}

	// Resolve the actor's credential ID for activity history.
	if role == "officer" {
		_, err = ctrl.Service.Query(c, `
			INSERT INTO activity_history(report_id,actor_id,status_after,note)
			SELECT $1, credential_id, $2::report_status, $3
			FROM officers WHERE id=$4
		`, id, req.Status, req.Note, actorID)
	} else {
		_, err = ctrl.Service.Query(c, `
			INSERT INTO activity_history(report_id,actor_id,status_after,note)
			SELECT $1, credential_id, $2::report_status, $3
			FROM admins WHERE id=$4
		`, id, req.Status, req.Note, actorID)
	}
	if err != nil {
		log.Printf("insert activity history: %v", err)
	}

	_, err = ctrl.Service.Query(c, `
		INSERT INTO notifications(recipient_id,report_id,type)
		SELECT credential_id,$1,$2 FROM users WHERE id=$3
	`, id, "Report status: "+req.Status, rows[0]["user_id"])
	if err != nil {
		log.Printf("insert report notification: %v", err)
	}

	c.JSON(200, gin.H{"success": true, "message": "Report updated successfully"})
}

func (ctrl *Controller) GetAdminSLABenchmark(c *gin.Context) {
	ctrl.query(c, `
		SELECT priority,
		       COUNT(*) AS total_reports,
		       COUNT(*) FILTER (WHERE status='Resolved') AS resolved_reports,
		       COUNT(*) FILTER (WHERE due_at<NOW() AND status NOT IN ('Resolved','Closed')) AS overdue_reports,
		       ROUND(AVG(sla_hours)::numeric,2) AS average_sla_hours
		FROM reports
		GROUP BY priority
		ORDER BY priority
	`)
}

func (ctrl *Controller) GetOfficerSLABenchmark(c *gin.Context) {
	ctrl.query(c, `
		SELECT priority,
		       COUNT(*) AS total_reports,
		       COUNT(*) FILTER (WHERE status='Resolved') AS resolved_reports,
		       COUNT(*) FILTER (WHERE due_at<NOW() AND status NOT IN ('Resolved','Closed')) AS overdue_reports,
		       ROUND(AVG(sla_hours)::numeric,2) AS average_sla_hours
		FROM reports
		WHERE officer_id=$1
		GROUP BY priority
		ORDER BY priority
	`, userID(c))
}

func (ctrl *Controller) CreateCategory(c *gin.Context) {
	var req struct {
		AgencyID    *int   `json:"agency_id" binding:"omitempty,gt=0"`
		Name        string `json:"name" binding:"required,min=2,max=255"`
		Description string `json:"description" binding:"omitempty,max=1000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "Invalid category data")
		return
	}
	ctrl.exec(c, `INSERT INTO categories(agency_id,name,description) VALUES($1,$2,$3)`, req.AgencyID, req.Name, req.Description)
}

func (ctrl *Controller) UpdateCategory(c *gin.Context) {
	id, valid := pathID(c)
	if !valid {
		fail(c, 400, "Invalid category ID")
		return
	}
	var req struct {
		AgencyID    *int    `json:"agency_id" binding:"omitempty,gt=0"`
		Name        *string `json:"name" binding:"omitempty,min=2,max=255"`
		Description *string `json:"description" binding:"omitempty,max=1000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "Invalid category data")
		return
	}
	ctrl.exec(c, `UPDATE categories SET agency_id=COALESCE($1,agency_id),name=COALESCE($2,name),description=COALESCE($3,description),updated_at=NOW() WHERE id=$4`, req.AgencyID, req.Name, req.Description, id)
}
func (ctrl *Controller) GetAgencies(c *gin.Context) {
	ctrl.query(c, `SELECT id,name,description,email,phone,address,created_at,updated_at FROM agencies ORDER BY name`)
}
func (ctrl *Controller) CreateAgency(c *gin.Context) {
	var req struct {
		Name        string  `json:"name" binding:"required,min=2,max=255"`
		Description *string `json:"description" binding:"omitempty,max=1000"`
		Email       *string `json:"email" binding:"omitempty,email"`
		Phone       *string `json:"phone" binding:"omitempty,max=50"`
		Address     *string `json:"address" binding:"omitempty,max=500"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "Invalid agency data")
		return
	}
	ctrl.exec(c, `INSERT INTO agencies(name,description,email,phone,address) VALUES($1,$2,$3,$4,$5)`, req.Name, req.Description, req.Email, req.Phone, req.Address)
}

func (ctrl *Controller) UpdateAgency(c *gin.Context) {
	id, valid := pathID(c)
	if !valid {
		fail(c, 400, "Invalid agency ID")
		return
	}
	var req struct {
		Name        *string `json:"name" binding:"omitempty,min=2,max=255"`
		Description *string `json:"description" binding:"omitempty,max=1000"`
		Email       *string `json:"email" binding:"omitempty,email"`
		Phone       *string `json:"phone" binding:"omitempty,max=50"`
		Address     *string `json:"address" binding:"omitempty,max=500"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "Invalid agency data")
		return
	}
	ctrl.exec(c, `UPDATE agencies SET name=COALESCE($1,name),description=COALESCE($2,description),email=COALESCE($3,email),phone=COALESCE($4,phone),address=COALESCE($5,address),updated_at=NOW() WHERE id=$6`, req.Name, req.Description, req.Email, req.Phone, req.Address, id)
}
func (ctrl *Controller) GetOfficers(c *gin.Context) {
	ctrl.query(c, `SELECT o.id,o.name,o.badge_number,o.division,o.status,o.agency_id,a.name AS agency,c.email FROM officers o JOIN credentials c ON c.id=o.credential_id LEFT JOIN agencies a ON a.id=o.agency_id ORDER BY o.name`)
}
func (ctrl *Controller) CreateOfficer(c *gin.Context) {
	var req struct {
		Name        string `json:"name" binding:"required,min=2,max=255"`
		Email       string `json:"email" binding:"required,email"`
		Password    string `json:"password" binding:"required,min=8"`
		AgencyID    *int   `json:"agency_id" binding:"omitempty,gt=0"`
		BadgeNumber string `json:"badge_number" binding:"required,max=100"`
		Division    string `json:"division" binding:"required,oneof=Lead Member"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, 400, "Invalid officer data: division must be Lead or Member")
		return
	}

	hashed := a2id.NewRecommendedHashConfig().GenHash(req.Password)
	rows, err := ctrl.Service.Query(c, `
		WITH credential AS (
			INSERT INTO credentials(email,password,role)
			VALUES($1,$2,'officer') RETURNING id
		)
		INSERT INTO officers(credential_id,agency_id,name,badge_number,division)
		SELECT id,$3,$4,$5,$6 FROM credential
		RETURNING id,name,badge_number,division
	`, strings.TrimSpace(req.Email), hashed, req.AgencyID, req.Name, req.BadgeNumber, req.Division)
	if err != nil {
		log.Printf("create officer: %v", err)
		fail(c, 409, "Could not create officer; email or badge number may already exist")
		return
	}
	c.JSON(201, gin.H{"success": true, "message": "Officer created successfully", "data": rows})
}
func (ctrl *Controller) GetOfficerAccount(c *gin.Context) {
	role := c.GetString("role")
	if role == "admin" {
		ctrl.query(c, `
			SELECT o.id,o.name,o.badge_number,o.division,o.status,o.agency_id,
			       a.name AS agency,c.email
			FROM officers o
			JOIN credentials c ON c.id=o.credential_id
			LEFT JOIN agencies a ON a.id=o.agency_id
			ORDER BY o.name
		`)
		return
	}

	if role != "officer" {
		fail(c, 403, "Forbidden")
		return
	}

	// Only Lead officers may view the officer account endpoint.
	rows, err := ctrl.Service.Query(c, `
		SELECT o.id,o.name,o.badge_number,o.division,o.status,o.agency_id,
		       a.name AS agency,c.email
		FROM officers o
		JOIN credentials c ON c.id=o.credential_id
		LEFT JOIN agencies a ON a.id=o.agency_id
		WHERE o.id=$1 AND o.division='Lead'
	`, userID(c))
	if err != nil {
		log.Printf("get officer account: %v", err)
		fail(c, 500, "Failed to retrieve officer account")
		return
	}
	if len(rows) == 0 {
		fail(c, 403, "Only Lead officers can access this account")
		return
	}
	ok(c, rows)
}
func (ctrl *Controller) GetOfficerQueue(c *gin.Context) {
	ctrl.query(c, `SELECT r.id,r.reference,r.title,r.description,r.district,r.place,r.address,r.status::text AS status,r.priority,r.due_at,r.created_at,cat.name AS category FROM reports r LEFT JOIN categories cat ON cat.id=r.category_id WHERE r.officer_id=$1 AND r.status NOT IN ('Resolved','Closed') ORDER BY r.due_at NULLS LAST,r.created_at`, userID(c))
}
