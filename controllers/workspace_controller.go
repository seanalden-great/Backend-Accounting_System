// controllers/workspace_controller.go
package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"accounting-be/models"
)

type WorkspaceController struct {
	DB *gorm.DB

	schemaOnce       sync.Once
	hasListExtCols   bool
	hasCardArcCol    bool
}

const (
	workspaceModuleName        = "Workspace"
	workspacePresenceTTLSecond = 45
)

var (
	reWsHttpPrefix = regexp.MustCompile(`(?i)^https?://`)
	reWsLikelyURL  = regexp.MustCompile(`(?i)^(https?://|www\.|docs\.google\.com|drive\.google\.com|sheets\.google\.com|slides\.google\.com)`)
	reWsWwwPrefix  = regexp.MustCompile(`(?i)^www\.`)
	reWsSafeExt    = regexp.MustCompile(`[^a-z0-9]`)
)

type wsAutomationRule struct {
	ID          string  `json:"id"`
	Trigger     string  `json:"trigger"`
	ActionType  string  `json:"action_type"`
	ActionValue *string `json:"action_value"`
	Label       string  `json:"label"`
	Enabled     bool    `json:"enabled"`
	LastRunDate *string `json:"last_run_date"`
}

type wsChangeItem struct {
	Field  string      `json:"field"`
	Label  string      `json:"label"`
	Before interface{} `json:"before"`
	After  interface{} `json:"after"`
}

type wsUserInfo struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

// ==================== SCHEMA & RBAC HELPERS ====================

func (wc *WorkspaceController) detectSchema() {
	wc.schemaOnce.Do(func() {
		m := wc.DB.Migrator()
		wc.hasListExtCols = m.HasColumn("workspace_lists", "is_pinned") &&
			m.HasColumn("workspace_lists", "is_archived") &&
			m.HasColumn("workspace_lists", "watcher_ids") &&
			m.HasColumn("workspace_lists", "automation_rules")
		wc.hasCardArcCol = m.HasColumn("workspace_cards", "is_archived")
	})
}

func (wc *WorkspaceController) canAction(c *gin.Context, action string) bool {
	role := ""
	if r, exists := c.Get("role"); exists {
		role = fmt.Sprint(r)
	}
	if role == "" {
		return true
	}
	rolePerms := getCachedRolePermissions(wc.DB, false)
	if len(rolePerms) == 0 {
		return true
	}
	modPerms, ok := rolePerms[role]
	if !ok {
		return false
	}
	actions, ok := modPerms[workspaceModuleName]
	if !ok {
		return false
	}
	for _, a := range actions {
		if a == action {
			return true
		}
	}
	return false
}

func (wc *WorkspaceController) denyUnless(c *gin.Context, actions []string, msg string) bool {
	for _, a := range actions {
		if wc.canAction(c, a) {
			return false
		}
	}
	c.JSON(http.StatusForbidden, gin.H{"status": "error", "message": msg})
	return true
}

func (wc *WorkspaceController) workspacePermissions(c *gin.Context) gin.H {
	return gin.H{
		"can_create": wc.canAction(c, "C"),
		"can_read":   wc.canAction(c, "R"),
		"can_update": wc.canAction(c, "U"),
		"can_delete": wc.canAction(c, "D"),
	}
}

func getWorkspaceUserID(c *gin.Context) *uint {
	val, exists := c.Get("user_id")
	if !exists || val == nil {
		return nil
	}
	var uid uint64
	switch v := val.(type) {
	case uint:
		uid = uint64(v)
	case int:
		if v > 0 {
			uid = uint64(v)
		}
	case int64:
		if v > 0 {
			uid = uint64(v)
		}
	case float64:
		if v > 0 {
			uid = uint64(v)
		}
	default:
		parsed, err := strconv.ParseUint(strings.TrimSpace(fmt.Sprint(v)), 10, 64)
		if err == nil {
			uid = parsed
		}
	}
	if uid == 0 {
		return nil
	}
	u := uint(uid)
	return &u
}

func parseUintParam(c *gin.Context, key string) (uint, bool) {
	v, err := strconv.ParseUint(strings.TrimSpace(c.Param(key)), 10, 64)
	if err != nil || v == 0 {
		return 0, false
	}
	return uint(v), true
}

// ==================== UTILITY HELPERS ====================

func wsRandomHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func wsTruncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen])
}

func wsMarshalJSON(v interface{}, fallback string) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fallback
	}
	return string(b)
}

func wsParseStringSlice(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

func wsParseUintSlice(raw string) []uint {
	if strings.TrimSpace(raw) == "" {
		return []uint{}
	}
	var out []uint
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []uint{}
	}
	return out
}

func wsParseAutomationRules(raw string) []wsAutomationRule {
	if strings.TrimSpace(raw) == "" {
		return []wsAutomationRule{}
	}
	var out []wsAutomationRule
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []wsAutomationRule{}
	}
	return out
}

func wsParseChanges(raw string) []wsChangeItem {
	if strings.TrimSpace(raw) == "" {
		return []wsChangeItem{}
	}
	var out []wsChangeItem
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []wsChangeItem{}
	}
	return out
}

func wsNormalizeURL(rawURL string) string {
	u := strings.TrimSpace(rawURL)
	if u == "" {
		return ""
	}
	if !reWsHttpPrefix.MatchString(u) {
		u = "https://" + u
	}
	return u
}

func wsIsLikelyURL(text string) bool {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || strings.ContainsAny(trimmed, " \t\n\r") {
		return false
	}
	return reWsLikelyURL.MatchString(trimmed)
}

func wsDeriveLinkLabel(rawURL string) string {
	lower := strings.ToLower(rawURL)
	switch {
	case strings.Contains(lower, "docs.google.com/document"):
		return "Google Docs"
	case strings.Contains(lower, "docs.google.com/spreadsheets"):
		return "Google Sheets"
	case strings.Contains(lower, "docs.google.com/presentation"):
		return "Google Slides"
	case strings.Contains(lower, "drive.google.com"):
		return "Google Drive"
	}
	if parsed, err := url.Parse(rawURL); err == nil && parsed.Host != "" {
		return reWsWwwPrefix.ReplaceAllString(parsed.Host, "")
	}
	return wsTruncate(rawURL, 60)
}

func wsResolveFileURL(disk, path string) string {
	p := strings.TrimSpace(path)
	if disk == "url" || strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") {
		return p
	}
	baseURL := strings.TrimRight(os.Getenv("APP_URL"), "/")
	if baseURL != "" {
		return baseURL + "/uploads/" + strings.TrimLeft(p, "/")
	}
	return "/uploads/" + strings.TrimLeft(p, "/")
}

func wsSaveUploadedFile(c *gin.Context, fh *multipart.FileHeader) (string, error) {
	if fh.Size > 50*1024*1024 {
		return "", errors.New("ukuran file maksimal 50 MB")
	}
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(fh.Filename), "."))
	safeExt := reWsSafeExt.ReplaceAllString(ext, "")
	storedName := wsRandomHex(16)
	if safeExt != "" {
		storedName += "." + safeExt
	}

	uploadDir := filepath.Join("uploads", "workspace_files")
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", err
	}
	fullPath := filepath.Join(uploadDir, storedName)
	if err := c.SaveUploadedFile(fh, fullPath); err != nil {
		return "", err
	}
	return filepath.ToSlash(filepath.Join("workspace_files", storedName)), nil
}

func wsDeleteLocalFile(att models.WorkspaceAttachment) {
	attType := att.AttachmentType
	if attType == "" {
		if att.Disk == "url" {
			attType = "link"
		} else {
			attType = "file"
		}
	}
	if attType != "file" || strings.TrimSpace(att.FilePath) == "" {
		return
	}
	_ = os.Remove(filepath.Join("uploads", filepath.FromSlash(att.FilePath)))
}

// ==================== SORTING, AUTOMATION, ACTIVITY & PRESENCE ====================

func (wc *WorkspaceController) applySortCardsInList(tx *gorm.DB, listID uint, sortBy string) {
	wc.detectSchema()
	q := tx.Table("workspace_cards").Select("id").Where("list_id = ?", listID)
	if wc.hasCardArcCol {
		q = q.Where("is_archived = ?", false)
	}

	switch sortBy {
	case "newest":
		q = q.Order("created_at DESC, id DESC")
	case "oldest":
		q = q.Order("created_at ASC, id ASC")
	case "title_asc":
		q = q.Order("LOWER(title) ASC, id ASC")
	case "title_desc":
		q = q.Order("LOWER(title) DESC, id ASC")
	case "due_date":
		q = q.Order("CASE WHEN due_date IS NULL THEN 1 ELSE 0 END ASC, due_date ASC, id ASC")
	default:
		q = q.Order("position ASC, id ASC")
	}

	var ids []uint
	q.Pluck("id", &ids)
	for idx, cid := range ids {
		tx.Table("workspace_cards").Where("id = ?", cid).Update("position", idx)
	}
}

func (wc *WorkspaceController) runCardAddedAutomations(tx *gorm.DB, list models.WorkspaceList, card *models.WorkspaceCard) {
	wc.detectSchema()
	if !wc.hasListExtCols {
		return
	}

	rules := wsParseAutomationRules(list.AutomationRules)
	if len(rules) == 0 {
		return
	}

	var sortAfter string
	for _, rule := range rules {
		if !rule.Enabled || rule.Trigger != "when_card_added" {
			continue
		}
		val := ""
		if rule.ActionValue != nil {
			val = strings.TrimSpace(*rule.ActionValue)
		}

		switch rule.ActionType {
		case "add_label":
			if val != "" {
				labels := wsParseStringSlice(card.Labels)
				exists := false
				for _, l := range labels {
					if l == val {
						exists = true
						break
					}
				}
				if !exists {
					labels = append(labels, val)
					raw := wsMarshalJSON(labels, "[]")
					card.Labels = raw
					tx.Table("workspace_cards").Where("id = ?", card.ID).Update("labels", raw)
				}
			}
		case "assign_member":
			if uid, err := strconv.ParseUint(val, 10, 64); err == nil && uid > 0 {
				assignees := wsParseUintSlice(card.AssigneeIDs)
				exists := false
				for _, a := range assignees {
					if a == uint(uid) {
						exists = true
						break
					}
				}
				if !exists {
					assignees = append(assignees, uint(uid))
					raw := wsMarshalJSON(assignees, "[]")
					card.AssigneeIDs = raw
					tx.Table("workspace_cards").Where("id = ?", card.ID).Update("assignee_ids", raw)
				}
			}
		case "mark_complete":
			card.IsCompleted = true
			tx.Table("workspace_cards").Where("id = ?", card.ID).Update("is_completed", true)
		case "sort_by":
			if val != "" {
				sortAfter = val
			}
		}
	}

	if sortAfter != "" {
		wc.applySortCardsInList(tx, list.ID, sortAfter)
		tx.First(card, card.ID)
	}
}

func (wc *WorkspaceController) recordActivity(
	tx *gorm.DB,
	boardID uint,
	userID *uint,
	action, targetType, targetTitle, summary string,
	changes []wsChangeItem,
	listID, cardID *uint,
) {
	var titlePtr *string
	if strings.TrimSpace(targetTitle) != "" {
		t := wsTruncate(targetTitle, 250)
		titlePtr = &t
	}
	act := models.WorkspaceActivity{
		BoardID:     boardID,
		ListID:      listID,
		CardID:      cardID,
		UserID:      userID,
		Action:      action,
		TargetType:  targetType,
		TargetTitle: titlePtr,
		Summary:     wsTruncate(summary, 495),
		Changes:     wsMarshalJSON(changes, "[]"),
	}
	_ = tx.Create(&act).Error
}

func (wc *WorkspaceController) touchPresence(boardID uint, userID *uint, activeCardID *uint) {
	if userID == nil || *userID == 0 {
		return
	}
	var existing models.WorkspacePresence
	err := wc.DB.Where("board_id = ? AND user_id = ?", boardID, *userID).First(&existing).Error
	now := time.Now()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		_ = wc.DB.Create(&models.WorkspacePresence{
			BoardID:      boardID,
			UserID:       *userID,
			ActiveCardID: activeCardID,
			LastSeenAt:   now,
		}).Error
		return
	}
	if err == nil {
		_ = wc.DB.Model(&existing).Updates(map[string]interface{}{
			"active_card_id": activeCardID,
			"last_seen_at":   now,
		}).Error
	}
}

func (wc *WorkspaceController) loadUserMap() map[uint]wsUserInfo {
	var users []wsUserInfo
	wc.DB.Table("users").Select("id, name, COALESCE(full_name, '') AS full_name, COALESCE(role, 'Staff') AS role").Scan(&users)
	res := make(map[uint]wsUserInfo, len(users))
	for _, u := range users {
		res[u.ID] = u
	}
	return res
}

func displayUserName(u *wsUserInfo, fallback string) string {
	if u == nil {
		return fallback
	}
	if strings.TrimSpace(u.FullName) != "" {
		return strings.TrimSpace(u.FullName)
	}
	if strings.TrimSpace(u.Name) != "" {
		return strings.TrimSpace(u.Name)
	}
	return fallback
}

func (wc *WorkspaceController) getOnlineUsers(boardID uint, userMap map[uint]wsUserInfo) []gin.H {
	cutoff := time.Now().Add(-workspacePresenceTTLSecond * time.Second)
	var presences []models.WorkspacePresence
	wc.DB.Where("board_id = ? AND last_seen_at >= ?", boardID, cutoff).
		Order("last_seen_at DESC").
		Find(&presences)

	cardIDs := []uint{}
	seenCard := map[uint]bool{}
	for _, p := range presences {
		if p.ActiveCardID != nil && *p.ActiveCardID > 0 && !seenCard[*p.ActiveCardID] {
			seenCard[*p.ActiveCardID] = true
			cardIDs = append(cardIDs, *p.ActiveCardID)
		}
	}

	cardTitles := map[uint]string{}
	if len(cardIDs) > 0 {
		var cRows []struct {
			ID    uint
			Title string
		}
		wc.DB.Table("workspace_cards").Select("id, title").Where("id IN ?", cardIDs).Scan(&cRows)
		for _, cr := range cRows {
			cardTitles[cr.ID] = cr.Title
		}
	}

	out := make([]gin.H, 0, len(presences))
	for _, p := range presences {
		u, ok := userMap[p.UserID]
		if !ok {
			continue
		}
		var activeTitle interface{}
		if p.ActiveCardID != nil {
			if t, exists := cardTitles[*p.ActiveCardID]; exists {
				activeTitle = t
			}
		}
		out = append(out, gin.H{
			"id":                u.ID,
			"name":              u.Name,
			"full_name":         u.FullName,
			"role":              u.Role,
			"active_card_id":    p.ActiveCardID,
			"active_card_title": activeTitle,
			"last_seen_at":      p.LastSeenAt.Format(time.RFC3339),
		})
	}
	return out
}

func (wc *WorkspaceController) getBoardActivities(boardID uint, limit int, userMap map[uint]wsUserInfo) []gin.H {
	var acts []models.WorkspaceActivity
	wc.DB.Where("board_id = ?", boardID).Order("id DESC").Limit(limit).Find(&acts)

	out := make([]gin.H, 0, len(acts))
	for _, act := range acts {
		userName := "Sistem"
		userRole := "Staff"
		if act.UserID != nil {
			if u, ok := userMap[*act.UserID]; ok {
				userName = displayUserName(&u, "Sistem")
				userRole = u.Role
			}
		}
		out = append(out, gin.H{
			"id":           act.ID,
			"board_id":     act.BoardID,
			"list_id":      act.ListID,
			"card_id":      act.CardID,
			"user_id":      act.UserID,
			"user_name":    userName,
			"user_role":    userRole,
			"action":       act.Action,
			"target_type":  act.TargetType,
			"target_title": act.TargetTitle,
			"summary":      act.Summary,
			"changes":      wsParseChanges(act.Changes),
			"created_at":   act.CreatedAt.Format(time.RFC3339),
		})
	}
	return out
}

// ==================== FORMATTERS (BATCH LOAD TANPA N+1) ====================

func (wc *WorkspaceController) formatAttachment(att models.WorkspaceAttachment, userMap map[uint]wsUserInfo) gin.H {
	attType := att.AttachmentType
	if attType == "" {
		if att.Disk == "url" {
			attType = "link"
		} else {
			attType = "file"
		}
	}
	disk := att.Disk
	if disk == "" {
		disk = "public"
	}
	fileURL := att.FilePath
	if attType != "link" {
		fileURL = wsResolveFileURL(disk, att.FilePath)
	}

	uploaderName := "User"
	if att.UploadedBy != nil {
		if u, ok := userMap[*att.UploadedBy]; ok {
			uploaderName = displayUserName(&u, "User")
		}
	}

	return gin.H{
		"id":              att.ID,
		"card_id":         att.CardID,
		"attachment_type": attType,
		"file_name":       att.FileName,
		"mime_type":       att.MimeType,
		"file_size":       att.FileSize,
		"is_image":        att.IsImage,
		"url":             fileURL,
		"uploaded_by":     att.UploadedBy,
		"uploader_name":   uploaderName,
		"created_at":      att.CreatedAt.Format(time.RFC3339),
	}
}

func (wc *WorkspaceController) hydrateCards(cards []models.WorkspaceCard, userMap map[uint]wsUserInfo) []gin.H {
	if len(cards) == 0 {
		return []gin.H{}
	}
	ids := make([]uint, 0, len(cards))
	for _, c := range cards {
		ids = append(ids, c.ID)
	}

	var allAtts []models.WorkspaceAttachment
	wc.DB.Where("card_id IN ?", ids).Order("id ASC").Find(&allAtts)
	attMap := map[uint][]gin.H{}
	for _, a := range allAtts {
		attMap[a.CardID] = append(attMap[a.CardID], wc.formatAttachment(a, userMap))
	}

	var allChecks []models.WorkspaceChecklist
	wc.DB.Where("card_id IN ?", ids).Order("position ASC, id ASC").Find(&allChecks)
	checkMap := map[uint][]gin.H{}
	for _, ck := range allChecks {
		checkMap[ck.CardID] = append(checkMap[ck.CardID], gin.H{
			"id":       ck.ID,
			"card_id":  ck.CardID,
			"title":    ck.Title,
			"is_done":  ck.IsDone,
			"position": ck.Position,
		})
	}

	var allComms []models.WorkspaceComment
	wc.DB.Where("card_id IN ?", ids).Order("id ASC").Find(&allComms)
	commMap := map[uint][]gin.H{}
	for _, cm := range allComms {
		uName := "Sistem"
		if cm.UserID != nil {
			if u, ok := userMap[*cm.UserID]; ok {
				uName = displayUserName(&u, "Sistem")
			}
		}
		commMap[cm.CardID] = append(commMap[cm.CardID], gin.H{
			"id":         cm.ID,
			"card_id":    cm.CardID,
			"user_id":    cm.UserID,
			"user_name":  uName,
			"body":       cm.Body,
			"is_system":  cm.IsSystem,
			"created_at": cm.CreatedAt.Format(time.RFC3339),
		})
	}

	out := make([]gin.H, 0, len(cards))
	for _, card := range cards {
		atts := attMap[card.ID]
		if atts == nil {
			atts = []gin.H{}
		}
		var coverURL interface{}
		if card.CoverAttachmentID != nil {
			for _, a := range atts {
				if a["id"].(uint) == *card.CoverAttachmentID && a["is_image"].(bool) {
					coverURL = a["url"]
					break
				}
			}
		}
		checks := checkMap[card.ID]
		if checks == nil {
			checks = []gin.H{}
		}
		comms := commMap[card.ID]
		if comms == nil {
			comms = []gin.H{}
		}
		refCode := ""
		if card.ReferenceCode != nil {
			refCode = *card.ReferenceCode
		}

		out = append(out, gin.H{
			"id":                  card.ID,
			"board_id":            card.BoardID,
			"list_id":             card.ListID,
			"title":               card.Title,
			"description":         card.Description,
			"reference_code":      refCode,
			"labels":              wsParseStringSlice(card.Labels),
			"assignee_ids":        wsParseUintSlice(card.AssigneeIDs),
			"due_date":            card.DueDate,
			"is_completed":        card.IsCompleted,
			"cover_attachment_id": card.CoverAttachmentID,
			"cover_url":           coverURL,
			"position":            card.Position,
			"created_by":          card.CreatedBy,
			"created_at":          card.CreatedAt.Format(time.RFC3339),
			"updated_at":          card.UpdatedAt.Format(time.RFC3339),
			"attachments":         atts,
			"checklists":          checks,
			"comments":            comms,
		})
	}
	return out
}

func (wc *WorkspaceController) formatSingleCard(cardID uint) gin.H {
	var card models.WorkspaceCard
	wc.DB.First(&card, cardID)
	userMap := wc.loadUserMap()
	res := wc.hydrateCards([]models.WorkspaceCard{card}, userMap)
	if len(res) == 0 {
		return gin.H{}
	}
	return res[0]
}

func (wc *WorkspaceController) formatBoardPayload(board models.WorkspaceBoard, currentUserID *uint, userMap map[uint]wsUserInfo) gin.H {
	wc.detectSchema()

	listQ := wc.DB.Model(&models.WorkspaceList{}).Where("board_id = ?", board.ID)
	if wc.hasListExtCols {
		listQ = listQ.Where("is_archived = ?", false).Order("is_pinned DESC, position ASC, id ASC")
	} else {
		listQ = listQ.Order("position ASC, id ASC")
	}
	var lists []models.WorkspaceList
	listQ.Find(&lists)

	// Jalankan jadwal auto-sort (daily_sort / monday_sort)
	if wc.hasListExtCols {
		now := time.Now()
		todayDate := now.Format("2006-01-02")
		isMonday := now.Weekday() == time.Monday

		for i := range lists {
			rules := wsParseAutomationRules(lists[i].AutomationRules)
			changed := false
			for rIdx := range rules {
				if !rules[rIdx].Enabled {
					continue
				}
				lastRun := ""
				if rules[rIdx].LastRunDate != nil {
					lastRun = *rules[rIdx].LastRunDate
				}
				if (rules[rIdx].Trigger == "daily_sort" && lastRun != todayDate) ||
					(rules[rIdx].Trigger == "monday_sort" && isMonday && lastRun != todayDate) {
					sortKey := "newest"
					if rules[rIdx].ActionValue != nil && *rules[rIdx].ActionValue != "" {
						sortKey = *rules[rIdx].ActionValue
					}
					wc.applySortCardsInList(wc.DB, lists[i].ID, sortKey)
					td := todayDate
					rules[rIdx].LastRunDate = &td
					changed = true
				}
			}
			if changed {
				raw := wsMarshalJSON(rules, "[]")
				lists[i].AutomationRules = raw
				wc.DB.Table("workspace_lists").Where("id = ?", lists[i].ID).Update("automation_rules", raw)
			}
		}
	}

	// Muat semua kartu aktif pada board sekaligus
	listIDs := make([]uint, 0, len(lists))
	for _, l := range lists {
		listIDs = append(listIDs, l.ID)
	}

	cardsByList := map[uint][]gin.H{}
	if len(listIDs) > 0 {
		cardQ := wc.DB.Model(&models.WorkspaceCard{}).Where("list_id IN ?", listIDs)
		if wc.hasCardArcCol {
			cardQ = cardQ.Where("is_archived = ?", false)
		}
		var allCards []models.WorkspaceCard
		cardQ.Order("position ASC, id ASC").Find(&allCards)

		hydrated := wc.hydrateCards(allCards, userMap)
		for _, hc := range hydrated {
			lid := hc["list_id"].(uint)
			cardsByList[lid] = append(cardsByList[lid], hc)
		}
	}

	archivedLists := []gin.H{}
	if wc.hasListExtCols {
		var al []struct {
			ID    uint
			Title string
		}
		wc.DB.Table("workspace_lists").Select("id, title").
			Where("board_id = ? AND is_archived = ?", board.ID, true).
			Order("id DESC").Scan(&al)
		for _, r := range al {
			archivedLists = append(archivedLists, gin.H{"id": r.ID, "title": r.Title})
		}
	}

	archivedCards := []gin.H{}
	if wc.hasCardArcCol {
		var ac []struct {
			ID            uint
			ListID        uint
			ListTitle     *string
			Title         string
			ReferenceCode *string
		}
		wc.DB.Table("workspace_cards c").
			Select("c.id, c.list_id, l.title AS list_title, c.title, c.reference_code").
			Joins("LEFT JOIN workspace_lists l ON c.list_id = l.id").
			Where("c.board_id = ? AND c.is_archived = ?", board.ID, true).
			Order("c.updated_at DESC").Limit(100).Scan(&ac)
		for _, r := range ac {
			lt := "-"
			if r.ListTitle != nil && *r.ListTitle != "" {
				lt = *r.ListTitle
			}
			rc := ""
			if r.ReferenceCode != nil {
				rc = *r.ReferenceCode
			}
			archivedCards = append(archivedCards, gin.H{
				"id":             r.ID,
				"list_id":        r.ListID,
				"list_title":     lt,
				"title":          r.Title,
				"reference_code": rc,
			})
		}
	}

	formattedLists := make([]gin.H, 0, len(lists))
	for _, l := range lists {
		watchers := wsParseUintSlice(l.WatcherIDs)
		isWatching := false
		if currentUserID != nil {
			for _, w := range watchers {
				if w == *currentUserID {
					isWatching = true
					break
				}
			}
		}
		cards := cardsByList[l.ID]
		if cards == nil {
			cards = []gin.H{}
		}
		formattedLists = append(formattedLists, gin.H{
			"id":               l.ID,
			"board_id":         l.BoardID,
			"title":            l.Title,
			"position":         l.Position,
			"is_pinned":        l.IsPinned,
			"is_archived":      l.IsArchived,
			"watcher_ids":      watchers,
			"is_watching":      isWatching,
			"automation_rules": wsParseAutomationRules(l.AutomationRules),
			"cards":            cards,
		})
	}

	theme := board.Theme
	if theme == "" {
		theme = "trello-blue"
	}

	return gin.H{
		"id":            board.ID,
		"name":          board.Name,
		"description":   board.Description,
		"theme":         theme,
		"is_starred":    board.IsStarred,
		"archivedLists": archivedLists,
		"archivedCards": archivedCards,
		"lists":         formattedLists,
	}
}

func (wc *WorkspaceController) ensureDefaultBoard(userID *uint) models.WorkspaceBoard {
	var existing models.WorkspaceBoard
	if err := wc.DB.Order("is_starred DESC, id ASC").First(&existing).Error; err == nil {
		return existing
	}

	var board models.WorkspaceBoard
	_ = wc.DB.Transaction(func(tx *gorm.DB) error {
		board = models.WorkspaceBoard{
			Name:        "PT MPM Accounting",
			Description: "Papan kerja & arsip dokumen akuntansi, rekening koran, KBD, dan memo internal.",
			Theme:       "trello-blue",
			IsStarred:   true,
			CreatedBy:   userID,
		}
		if err := tx.Create(&board).Error; err != nil {
			return err
		}
		defaults := []string{
			"Resource",
			`Ongoing "Daily & Monthly"`,
			"E-Statement",
			"To-Do (KBD)",
			"KBD Payment Complete (Bisa di print untuk di cek/acc)",
			"Done",
			"MEMO INTERNAL",
		}
		for idx, title := range defaults {
			if err := tx.Create(&models.WorkspaceList{
				BoardID:         board.ID,
				Title:           title,
				Position:        idx,
				WatcherIDs:      "[]",
				AutomationRules: "[]",
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return board
}

// ==================== BOARDS & PRESENCE ====================

// GET /api/workspace/boards?board_id=...
func (wc *WorkspaceController) Index(c *gin.Context) {
	if wc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat modul Workspace.") {
		return
	}

	userID := getWorkspaceUserID(c)
	defaultBoard := wc.ensureDefaultBoard(userID)

	var boards []struct {
		ID          uint   `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Theme       string `json:"theme"`
		IsStarred   bool   `json:"is_starred"`
	}
	wc.DB.Table("workspace_boards").
		Select("id, name, COALESCE(description, '') AS description, COALESCE(theme, 'trello-blue') AS theme, is_starred").
		Order("is_starred DESC, id ASC").
		Scan(&boards)

	activeBoard := defaultBoard
	if reqID, err := strconv.ParseUint(c.Query("board_id"), 10, 64); err == nil && reqID > 0 {
		var found models.WorkspaceBoard
		if err := wc.DB.First(&found, reqID).Error; err == nil {
			activeBoard = found
		}
	}

	wc.touchPresence(activeBoard.ID, userID, nil)

	userMap := wc.loadUserMap()
	var users []wsUserInfo
	wc.DB.Table("users").Select("id, name, COALESCE(full_name, '') AS full_name, COALESCE(role, 'Staff') AS role").Order("name ASC").Scan(&users)

	var currentUser interface{}
	if userID != nil {
		if u, ok := userMap[*userID]; ok {
			currentUser = u
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"boards":      boards,
			"activeBoard": wc.formatBoardPayload(activeBoard, userID, userMap),
			"users":       users,
			"currentUser": currentUser,
			"onlineUsers": wc.getOnlineUsers(activeBoard.ID, userMap),
			"activities":  wc.getBoardActivities(activeBoard.ID, 80, userMap),
			"permissions": wc.workspacePermissions(c),
		},
	})
}

// POST /api/workspace/boards/:id/presence
func (wc *WorkspaceController) Heartbeat(c *gin.Context) {
	if wc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat modul Workspace.") {
		return
	}
	boardID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID board tidak valid."})
		return
	}
	var board models.WorkspaceBoard
	if err := wc.DB.First(&board, boardID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Board tidak ditemukan."})
		return
	}

	var body struct {
		ActiveCardID *uint `json:"active_card_id"`
	}
	_ = c.ShouldBindJSON(&body)

	wc.touchPresence(board.ID, getWorkspaceUserID(c), body.ActiveCardID)
	userMap := wc.loadUserMap()

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"onlineUsers": wc.getOnlineUsers(board.ID, userMap),
			"activities":  wc.getBoardActivities(board.ID, 50, userMap),
		},
	})
}

// POST /api/workspace/boards/:id/leave
func (wc *WorkspaceController) LeavePresence(c *gin.Context) {
	boardID, ok := parseUintParam(c, "id")
	userID := getWorkspaceUserID(c)
	if ok && userID != nil {
		wc.DB.Where("board_id = ? AND user_id = ?", boardID, *userID).Delete(&models.WorkspacePresence{})
	}
	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

// GET /api/workspace/boards/:id/activities
func (wc *WorkspaceController) Activities(c *gin.Context) {
	if wc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin melihat aktivitas Workspace.") {
		return
	}
	boardID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID board tidak valid."})
		return
	}
	var count int64
	wc.DB.Model(&models.WorkspaceBoard{}).Where("id = ?", boardID).Count(&count)
	if count == 0 {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Board tidak ditemukan."})
		return
	}

	userMap := wc.loadUserMap()
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"activities": wc.getBoardActivities(boardID, 100, userMap),
		},
	})
}

// POST /api/workspace/boards
func (wc *WorkspaceController) StoreBoard(c *gin.Context) {
	if wc.denyUnless(c, []string{"C"}, "Akses ditolak: Anda tidak memiliki izin membuat board baru di Workspace.") {
		return
	}
	var input struct {
		Name        string `json:"name" binding:"required,max=150"`
		Description string `json:"description" binding:"max=500"`
		Theme       string `json:"theme" binding:"max=40"`
		WithPreset  bool   `json:"with_preset"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data board tidak valid: " + err.Error()})
		return
	}

	theme := strings.TrimSpace(input.Theme)
	if theme == "" {
		theme = "trello-blue"
	}
	userID := getWorkspaceUserID(c)
	var board models.WorkspaceBoard

	err := wc.DB.Transaction(func(tx *gorm.DB) error {
		board = models.WorkspaceBoard{
			Name:        strings.TrimSpace(input.Name),
			Description: input.Description,
			Theme:       theme,
			IsStarred:   false,
			CreatedBy:   userID,
		}
		if err := tx.Create(&board).Error; err != nil {
			return err
		}

		presetLists := []string{"To-Do", "In Progress", "Done"}
		if input.WithPreset {
			presetLists = []string{"Resource", "E-Statement", "To-Do (KBD)", "Done", "MEMO INTERNAL"}
		}
		for idx, title := range presetLists {
			if err := tx.Create(&models.WorkspaceList{
				BoardID:         board.ID,
				Title:           title,
				Position:        idx,
				WatcherIDs:      "[]",
				AutomationRules: "[]",
			}).Error; err != nil {
				return err
			}
		}

		wc.recordActivity(tx, board.ID, userID, "CREATE_BOARD", "board", board.Name,
			fmt.Sprintf(`Membuat board baru "%s"`, board.Name),
			[]wsChangeItem{{Field: "name", Label: "Nama Board", Before: nil, After: board.Name}},
			nil, nil)
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal membuat board: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": fmt.Sprintf(`Board "%s" berhasil dibuat.`, board.Name),
		"data":    wc.formatBoardPayload(board, userID, wc.loadUserMap()),
	})
}

// PUT /api/workspace/boards/:id
func (wc *WorkspaceController) UpdateBoard(c *gin.Context) {
	if wc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengubah pengaturan board Workspace.") {
		return
	}
	boardID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID board tidak valid."})
		return
	}
	var board models.WorkspaceBoard
	if err := wc.DB.First(&board, boardID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Board tidak ditemukan."})
		return
	}

	var input struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		Theme       *string `json:"theme"`
		IsStarred   *bool   `json:"is_starred"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data tidak valid: " + err.Error()})
		return
	}

	updates := map[string]interface{}{}
	changes := []wsChangeItem{}

	if input.Name != nil {
		n := strings.TrimSpace(*input.Name)
		if n == "" {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Nama board wajib diisi."})
			return
		}
		if n != board.Name {
			changes = append(changes, wsChangeItem{Field: "name", Label: "Nama Board", Before: board.Name, After: n})
		}
		updates["name"] = n
		board.Name = n
	}
	if input.Description != nil {
		updates["description"] = *input.Description
		board.Description = *input.Description
	}
	if input.Theme != nil {
		if *input.Theme != board.Theme {
			changes = append(changes, wsChangeItem{Field: "theme", Label: "Tema Board", Before: board.Theme, After: *input.Theme})
		}
		updates["theme"] = *input.Theme
		board.Theme = *input.Theme
	}
	if input.IsStarred != nil {
		if *input.IsStarred != board.IsStarred {
			bStr, aStr := "Biasa", "Favorit"
			if board.IsStarred {
				bStr, aStr = "Favorit", "Biasa"
			}
			changes = append(changes, wsChangeItem{Field: "is_starred", Label: "Status Favorit", Before: bStr, After: aStr})
		}
		updates["is_starred"] = *input.IsStarred
		board.IsStarred = *input.IsStarred
	}

	if len(updates) > 0 {
		wc.DB.Model(&board).Updates(updates)
	}
	if len(changes) > 0 {
		wc.recordActivity(wc.DB, board.ID, getWorkspaceUserID(c), "UPDATE_BOARD", "board", board.Name,
			fmt.Sprintf(`Memperbarui pengaturan board "%s"`, board.Name), changes, nil, nil)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Pengaturan board berhasil diperbarui.",
		"data":    wc.formatBoardPayload(board, getWorkspaceUserID(c), wc.loadUserMap()),
	})
}

// DELETE /api/workspace/boards/:id
func (wc *WorkspaceController) DestroyBoard(c *gin.Context) {
	if wc.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin menghapus board Workspace.") {
		return
	}
	boardID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID board tidak valid."})
		return
	}

	var totalBoards int64
	wc.DB.Model(&models.WorkspaceBoard{}).Count(&totalBoards)
	if totalBoards <= 1 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Minimal harus ada 1 board aktif di Workspace."})
		return
	}

	var board models.WorkspaceBoard
	if err := wc.DB.First(&board, boardID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Board tidak ditemukan."})
		return
	}

	var cardIDs []uint
	wc.DB.Table("workspace_cards").Where("board_id = ?", board.ID).Pluck("id", &cardIDs)
	if len(cardIDs) > 0 {
		var atts []models.WorkspaceAttachment
		wc.DB.Where("card_id IN ?", cardIDs).Find(&atts)
		for _, att := range atts {
			wsDeleteLocalFile(att)
		}
	}

	name := board.Name
	wc.DB.Delete(&board)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf(`Board "%s" berhasil dihapus.`, name),
	})
}

// ==================== LISTS (KOLOM) ====================

// POST /api/workspace/boards/:id/lists
func (wc *WorkspaceController) StoreList(c *gin.Context) {
	if wc.denyUnless(c, []string{"C"}, "Akses ditolak: Anda tidak memiliki izin menambahkan kolom di Workspace.") {
		return
	}
	boardID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID board tidak valid."})
		return
	}
	var board models.WorkspaceBoard
	if err := wc.DB.First(&board, boardID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Board tidak ditemukan."})
		return
	}

	var input struct {
		Title string `json:"title" binding:"required,max=180"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Judul kolom wajib diisi."})
		return
	}

	var count int64
	var maxPos int
	wc.DB.Model(&models.WorkspaceList{}).Where("board_id = ?", board.ID).Count(&count)
	wc.DB.Table("workspace_lists").Select("COALESCE(MAX(position), 0)").Where("board_id = ?", board.ID).Scan(&maxPos)

	pos := 0
	if count > 0 {
		pos = maxPos + 1
	}

	list := models.WorkspaceList{
		BoardID:         board.ID,
		Title:           strings.TrimSpace(input.Title),
		Position:        pos,
		WatcherIDs:      "[]",
		AutomationRules: "[]",
	}
	if err := wc.DB.Create(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menambahkan kolom."})
		return
	}

	wc.recordActivity(wc.DB, board.ID, getWorkspaceUserID(c), "CREATE_LIST", "list", list.Title,
		fmt.Sprintf(`Menambahkan kolom baru "%s"`, list.Title),
		[]wsChangeItem{{Field: "title", Label: "Nama Kolom", Before: nil, After: list.Title}},
		&list.ID, nil)

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Kolom baru berhasil ditambahkan.",
		"data": gin.H{
			"id":               list.ID,
			"board_id":         list.BoardID,
			"title":            list.Title,
			"position":         list.Position,
			"is_pinned":        false,
			"is_archived":      false,
			"watcher_ids":      []uint{},
			"is_watching":      false,
			"automation_rules": []wsAutomationRule{},
			"cards":            []gin.H{},
		},
	})
}

// PUT /api/workspace/lists/:id
func (wc *WorkspaceController) UpdateList(c *gin.Context) {
	if wc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengubah nama kolom di Workspace.") {
		return
	}
	listID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kolom tidak valid."})
		return
	}
	var list models.WorkspaceList
	if err := wc.DB.First(&list, listID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tidak ditemukan."})
		return
	}

	var input struct {
		Title string `json:"title" binding:"required,max=180"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Judul kolom wajib diisi."})
		return
	}

	oldTitle := list.Title
	newTitle := strings.TrimSpace(input.Title)
	wc.DB.Model(&list).Update("title", newTitle)
	list.Title = newTitle

	if oldTitle != newTitle {
		wc.recordActivity(wc.DB, list.BoardID, getWorkspaceUserID(c), "RENAME_LIST", "list", newTitle,
			fmt.Sprintf(`Mengubah nama kolom "%s" menjadi "%s"`, oldTitle, newTitle),
			[]wsChangeItem{{Field: "title", Label: "Nama Kolom", Before: oldTitle, After: newTitle}},
			&list.ID, nil)
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Nama kolom diperbarui.", "data": list})
}

// POST /api/workspace/lists/reorder
func (wc *WorkspaceController) ReorderLists(c *gin.Context) {
	if wc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengubah urutan kolom di Workspace.") {
		return
	}
	var input struct {
		BoardID uint   `json:"board_id" binding:"required,gte=1"`
		ListIDs []uint `json:"list_ids" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data urutan kolom tidak valid."})
		return
	}

	wc.detectSchema()
	getOrderTitles := func() []string {
		q := wc.DB.Table("workspace_lists").Where("board_id = ?", input.BoardID)
		if wc.hasListExtCols {
			q = q.Where("is_archived = ?", false)
		}
		var titles []string
		q.Order("position ASC, id ASC").Pluck("title", &titles)
		return titles
	}

	beforeOrder := getOrderTitles()
	_ = wc.DB.Transaction(func(tx *gorm.DB) error {
		for pos, lid := range input.ListIDs {
			tx.Table("workspace_lists").Where("id = ? AND board_id = ?", lid, input.BoardID).Update("position", pos)
		}
		return nil
	})
	afterOrder := getOrderTitles()

	beforeStr, afterStr := strings.Join(beforeOrder, " → "), strings.Join(afterOrder, " → ")
	if beforeStr != afterStr {
		wc.recordActivity(wc.DB, input.BoardID, getWorkspaceUserID(c), "REORDER_LIST", "list", "Urutan Kolom",
			"Mengubah posisi urutan kolom pada board",
			[]wsChangeItem{{Field: "order", Label: "Urutan Kolom", Before: beforeStr, After: afterStr}},
			nil, nil)
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

// DELETE /api/workspace/lists/:id
func (wc *WorkspaceController) DestroyList(c *gin.Context) {
	if wc.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin menghapus kolom di Workspace.") {
		return
	}
	listID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kolom tidak valid."})
		return
	}
	var list models.WorkspaceList
	if err := wc.DB.First(&list, listID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tidak ditemukan."})
		return
	}

	var cardIDs []uint
	wc.DB.Table("workspace_cards").Where("list_id = ?", list.ID).Pluck("id", &cardIDs)
	if len(cardIDs) > 0 {
		var atts []models.WorkspaceAttachment
		wc.DB.Where("card_id IN ?", cardIDs).Find(&atts)
		for _, att := range atts {
			wsDeleteLocalFile(att)
		}
	}

	boardID, listTitle, cardCount := list.BoardID, list.Title, len(cardIDs)
	wc.DB.Delete(&list)

	wc.recordActivity(wc.DB, boardID, getWorkspaceUserID(c), "DELETE_LIST", "list", listTitle,
		fmt.Sprintf(`Menghapus kolom "%s" (%d kartu)`, listTitle, cardCount),
		[]wsChangeItem{{Field: "list", Label: "Kolom Dihapus", Before: fmt.Sprintf("%s (%d kartu)", listTitle, cardCount), After: nil}},
		nil, nil)

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Kolom dan seluruh kartunya berhasil dihapus."})
}

// POST /api/workspace/lists/:id/copy
func (wc *WorkspaceController) CopyList(c *gin.Context) {
	if wc.denyUnless(c, []string{"C"}, "Akses ditolak: Anda tidak memiliki izin menyalin kolom di Workspace.") {
		return
	}
	listID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kolom tidak valid."})
		return
	}
	var srcList models.WorkspaceList
	if err := wc.DB.First(&srcList, listID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tidak ditemukan."})
		return
	}

	var input struct {
		Title string `json:"title" binding:"required,max=180"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Judul kolom baru wajib diisi."})
		return
	}

	wc.detectSchema()
	newTitle := strings.TrimSpace(input.Title)
	userID := getWorkspaceUserID(c)

	err := wc.DB.Transaction(func(tx *gorm.DB) error {
		tx.Table("workspace_lists").
			Where("board_id = ? AND position > ?", srcList.BoardID, srcList.Position).
			Update("position", gorm.Expr("position + 1"))

		cloned := models.WorkspaceList{
			BoardID:         srcList.BoardID,
			Title:           newTitle,
			Position:        srcList.Position + 1,
			WatcherIDs:      "[]",
			AutomationRules: "[]",
		}
		if err := tx.Create(&cloned).Error; err != nil {
			return err
		}

		cQ := tx.Model(&models.WorkspaceCard{}).Where("list_id = ?", srcList.ID)
		if wc.hasCardArcCol {
			cQ = cQ.Where("is_archived = ?", false)
		}
		var srcCards []models.WorkspaceCard
		cQ.Order("position ASC, id ASC").Find(&srcCards)

		for idx, sc := range srcCards {
			nc := models.WorkspaceCard{
				BoardID:       srcList.BoardID,
				ListID:        cloned.ID,
				Title:         sc.Title,
				Description:   sc.Description,
				ReferenceCode: sc.ReferenceCode,
				Labels:        sc.Labels,
				AssigneeIDs:   sc.AssigneeIDs,
				DueDate:       sc.DueDate,
				IsCompleted:   sc.IsCompleted,
				Position:      idx,
				CreatedBy:     userID,
			}
			if nc.Labels == "" {
				nc.Labels = "[]"
			}
			if nc.AssigneeIDs == "" {
				nc.AssigneeIDs = "[]"
			}
			if err := tx.Create(&nc).Error; err != nil {
				return err
			}

			var checks []models.WorkspaceChecklist
			tx.Where("card_id = ?", sc.ID).Order("position ASC, id ASC").Find(&checks)
			for _, ck := range checks {
				tx.Create(&models.WorkspaceChecklist{
					CardID: nc.ID, Title: ck.Title, IsDone: ck.IsDone, Position: ck.Position,
				})
			}

			var atts []models.WorkspaceAttachment
			tx.Where("card_id = ?", sc.ID).Find(&atts)
			for _, att := range atts {
				if att.AttachmentType == "link" || att.Disk == "url" {
					tx.Create(&models.WorkspaceAttachment{
						CardID: nc.ID, AttachmentType: "link", FileName: att.FileName,
						FilePath: att.FilePath, Disk: "url", MimeType: "text/uri-list",
						FileSize: 0, IsImage: false, UploadedBy: userID,
					})
				}
			}
		}

		wc.recordActivity(tx, srcList.BoardID, userID, "CREATE_LIST", "list", newTitle,
			fmt.Sprintf(`Menyalin kolom "%s" menjadi "%s" (%d kartu)`, srcList.Title, newTitle, len(srcCards)),
			[]wsChangeItem{{Field: "copy_list", Label: "Salin Kolom", Before: srcList.Title, After: newTitle}},
			&cloned.ID, nil)
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menyalin kolom: " + err.Error()})
		return
	}

	var board models.WorkspaceBoard
	wc.DB.First(&board, srcList.BoardID)
	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": fmt.Sprintf(`Kolom berhasil disalin sebagai "%s".`, newTitle),
		"data":    wc.formatBoardPayload(board, userID, wc.loadUserMap()),
	})
}

// POST /api/workspace/lists/:id/move
func (wc *WorkspaceController) MoveList(c *gin.Context) {
	if wc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin memindahkan kolom di Workspace.") {
		return
	}
	listID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kolom tidak valid."})
		return
	}
	var input struct {
		TargetBoardID  uint `json:"target_board_id" binding:"required,gte=1"`
		TargetPosition int  `json:"target_position" binding:"gte=0"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data tujuan pemindahan tidak valid."})
		return
	}

	var list models.WorkspaceList
	if err := wc.DB.First(&list, listID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tidak ditemukan."})
		return
	}

	wc.detectSchema()
	oldBoardID := list.BoardID
	userID := getWorkspaceUserID(c)

	_ = wc.DB.Transaction(func(tx *gorm.DB) error {
		if oldBoardID != input.TargetBoardID {
			tx.Table("workspace_lists").Where("id = ?", list.ID).Update("board_id", input.TargetBoardID)
			tx.Table("workspace_cards").Where("list_id = ?", list.ID).Update("board_id", input.TargetBoardID)
		}

		q := tx.Table("workspace_lists").Where("board_id = ? AND id != ?", input.TargetBoardID, list.ID)
		if wc.hasListExtCols {
			q = q.Where("is_archived = ?", false)
		}
		var sibIDs []uint
		q.Order("position ASC, id ASC").Pluck("id", &sibIDs)

		insertIdx := input.TargetPosition
		if insertIdx > len(sibIDs) {
			insertIdx = len(sibIDs)
		}
		ordered := make([]uint, 0, len(sibIDs)+1)
		ordered = append(ordered, sibIDs[:insertIdx]...)
		ordered = append(ordered, list.ID)
		ordered = append(ordered, sibIDs[insertIdx:]...)

		for idx, id := range ordered {
			tx.Table("workspace_lists").Where("id = ?", id).Update("position", idx)
		}

		var targetBoard models.WorkspaceBoard
		tx.First(&targetBoard, input.TargetBoardID)
		summary := fmt.Sprintf(`Memindahkan kolom "%s" ke posisi #%d`, list.Title, insertIdx+1)
		if oldBoardID != input.TargetBoardID {
			summary = fmt.Sprintf(`Memindahkan kolom "%s" ke board "%s"`, list.Title, targetBoard.Name)
		}
		wc.recordActivity(tx, oldBoardID, userID, "REORDER_LIST", "list", list.Title, summary,
			[]wsChangeItem{{Field: "move_list", Label: "Pindah Kolom", Before: nil, After: fmt.Sprintf("%s (#%d)", targetBoard.Name, insertIdx+1)}},
			&list.ID, nil)
		return nil
	})

	var currentBoard models.WorkspaceBoard
	wc.DB.First(&currentBoard, oldBoardID)
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf(`Kolom "%s" berhasil dipindahkan.`, list.Title),
		"data":    wc.formatBoardPayload(currentBoard, userID, wc.loadUserMap()),
	})
}

// POST /api/workspace/lists/:id/move-all-cards
func (wc *WorkspaceController) MoveAllCards(c *gin.Context) {
	if wc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin memindahkan kartu di Workspace.") {
		return
	}
	srcID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kolom tidak valid."})
		return
	}
	var input struct {
		TargetListID uint `json:"target_list_id" binding:"required,gte=1"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "target_list_id wajib diisi."})
		return
	}

	var srcList, tgtList models.WorkspaceList
	if err := wc.DB.First(&srcList, srcID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom asal tidak ditemukan."})
		return
	}
	if err := wc.DB.First(&tgtList, input.TargetListID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tujuan tidak ditemukan."})
		return
	}
	if srcList.ID == tgtList.ID {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Pilih kolom tujuan yang berbeda."})
		return
	}

	wc.detectSchema()
	movedCount := 0
	userID := getWorkspaceUserID(c)

	_ = wc.DB.Transaction(func(tx *gorm.DB) error {
		q := tx.Model(&models.WorkspaceCard{}).Where("list_id = ?", srcList.ID)
		if wc.hasCardArcCol {
			q = q.Where("is_archived = ?", false)
		}
		var cards []models.WorkspaceCard
		q.Order("position ASC, id ASC").Find(&cards)
		movedCount = len(cards)

		var tgtCount int64
		var maxPos int
		tx.Model(&models.WorkspaceCard{}).Where("list_id = ?", tgtList.ID).Count(&tgtCount)
		tx.Table("workspace_cards").Select("COALESCE(MAX(position), 0)").Where("list_id = ?", tgtList.ID).Scan(&maxPos)
		nextPos := 0
		if tgtCount > 0 {
			nextPos = maxPos + 1
		}

		for i := range cards {
			tx.Table("workspace_cards").Where("id = ?", cards[i].ID).Updates(map[string]interface{}{
				"list_id":  tgtList.ID,
				"board_id": tgtList.BoardID,
				"position": nextPos,
			})
			cards[i].ListID = tgtList.ID
			cards[i].BoardID = tgtList.BoardID
			cards[i].Position = nextPos
			nextPos++
			wc.runCardAddedAutomations(tx, tgtList, &cards[i])
		}

		if movedCount > 0 {
			wc.recordActivity(tx, srcList.BoardID, userID, "MOVE_CARD", "list", srcList.Title,
				fmt.Sprintf(`Memindahkan semua kartu (%d kartu) dari "%s" ke "%s"`, movedCount, srcList.Title, tgtList.Title),
				[]wsChangeItem{{Field: "move_all_cards", Label: "Pindah Semua Kartu", Before: srcList.Title, After: tgtList.Title}},
				&tgtList.ID, nil)
		}
		return nil
	})

	msg := "Tidak ada kartu aktif untuk dipindahkan."
	if movedCount > 0 {
		msg = fmt.Sprintf(`%d kartu dipindahkan ke "%s".`, movedCount, tgtList.Title)
	}
	var board models.WorkspaceBoard
	wc.DB.First(&board, srcList.BoardID)
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": msg,
		"data":    wc.formatBoardPayload(board, userID, wc.loadUserMap()),
	})
}

// POST /api/workspace/lists/:id/sort
func (wc *WorkspaceController) SortListCards(c *gin.Context) {
	if wc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengurutkan kartu di Workspace.") {
		return
	}
	listID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kolom tidak valid."})
		return
	}
	var input struct {
		SortBy string `json:"sort_by" binding:"required,oneof=newest oldest title_asc title_desc due_date"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Opsi pengurutan tidak valid."})
		return
	}

	var list models.WorkspaceList
	if err := wc.DB.First(&list, listID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tidak ditemukan."})
		return
	}

	labels := map[string]string{
		"newest":     "Terbaru dibuat",
		"oldest":     "Terlama dibuat",
		"title_asc":  "Abjad (A–Z)",
		"title_desc": "Abjad (Z–A)",
		"due_date":   "Tenggat Waktu",
	}
	userID := getWorkspaceUserID(c)

	_ = wc.DB.Transaction(func(tx *gorm.DB) error {
		wc.applySortCardsInList(tx, list.ID, input.SortBy)
		lbl := labels[input.SortBy]
		wc.recordActivity(tx, list.BoardID, userID, "REORDER_LIST", "list", list.Title,
			fmt.Sprintf(`Mengurutkan kartu di kolom "%s" berdasarkan %s`, list.Title, lbl),
			[]wsChangeItem{{Field: "sort_by", Label: "Urutkan Kartu", Before: nil, After: lbl}},
			&list.ID, nil)
		return nil
	})

	var board models.WorkspaceBoard
	wc.DB.First(&board, list.BoardID)
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf(`Kartu pada kolom "%s" berhasil diurutkan.`, list.Title),
		"data":    wc.formatBoardPayload(board, userID, wc.loadUserMap()),
	})
}

// POST /api/workspace/lists/:id/pin
func (wc *WorkspaceController) TogglePinList(c *gin.Context) {
	if wc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin menyematkan kolom di Workspace.") {
		return
	}
	wc.detectSchema()
	if !wc.hasListExtCols {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Kolom is_pinned belum tersedia di database."})
		return
	}
	listID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kolom tidak valid."})
		return
	}
	var list models.WorkspaceList
	if err := wc.DB.First(&list, listID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tidak ditemukan."})
		return
	}

	nextPin := !list.IsPinned
	wc.DB.Table("workspace_lists").Where("id = ?", list.ID).Update("is_pinned", nextPin)

	actionLbl, beforeLbl, afterLbl := "Melepas sematan (Unpin)", "Disematkan", "Biasa"
	msg := fmt.Sprintf(`Sematan kolom "%s" dilepas.`, list.Title)
	if nextPin {
		actionLbl, beforeLbl, afterLbl = "Menyematkan (Pin)", "Biasa", "Disematkan"
		msg = fmt.Sprintf(`Kolom "%s" disematkan di kiri.`, list.Title)
	}

	userID := getWorkspaceUserID(c)
	wc.recordActivity(wc.DB, list.BoardID, userID, "UPDATE_LIST", "list", list.Title,
		fmt.Sprintf(`%s kolom "%s"`, actionLbl, list.Title),
		[]wsChangeItem{{Field: "is_pinned", Label: "Pin Kolom", Before: beforeLbl, After: afterLbl}},
		&list.ID, nil)

	var board models.WorkspaceBoard
	wc.DB.First(&board, list.BoardID)
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": msg,
		"data":    wc.formatBoardPayload(board, userID, wc.loadUserMap()),
	})
}

// POST /api/workspace/lists/:id/watch
func (wc *WorkspaceController) ToggleWatchList(c *gin.Context) {
	if wc.denyUnless(c, []string{"R"}, "Akses ditolak: Anda tidak memiliki izin mengakses kolom Workspace.") {
		return
	}
	wc.detectSchema()
	if !wc.hasListExtCols {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Kolom watcher_ids belum tersedia di database."})
		return
	}
	listID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kolom tidak valid."})
		return
	}
	var list models.WorkspaceList
	if err := wc.DB.First(&list, listID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tidak ditemukan."})
		return
	}

	userID := getWorkspaceUserID(c)
	uid := uint(0)
	if userID != nil {
		uid = *userID
	}

	watchers := wsParseUintSlice(list.WatcherIDs)
	nextWatchers := make([]uint, 0, len(watchers)+1)
	found := false
	for _, w := range watchers {
		if w == uid {
			found = true
			continue
		}
		nextWatchers = append(nextWatchers, w)
	}
	isWatching := false
	if !found && uid > 0 {
		nextWatchers = append(nextWatchers, uid)
		isWatching = true
	}

	wc.DB.Table("workspace_lists").Where("id = ?", list.ID).Update("watcher_ids", wsMarshalJSON(nextWatchers, "[]"))

	msg := fmt.Sprintf(`Berhenti memantau kolom "%s".`, list.Title)
	if isWatching {
		msg = fmt.Sprintf(`Anda kini memantau (Watch) kolom "%s".`, list.Title)
	}
	var board models.WorkspaceBoard
	wc.DB.First(&board, list.BoardID)
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": msg,
		"data":    wc.formatBoardPayload(board, userID, wc.loadUserMap()),
	})
}

// POST /api/workspace/lists/:id/automation
func (wc *WorkspaceController) SaveListAutomation(c *gin.Context) {
	if wc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengatur Automation di Workspace.") {
		return
	}
	wc.detectSchema()
	if !wc.hasListExtCols {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Kolom automation_rules belum tersedia di database."})
		return
	}
	listID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kolom tidak valid."})
		return
	}
	var list models.WorkspaceList
	if err := wc.DB.First(&list, listID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tidak ditemukan."})
		return
	}

	var input struct {
		Mode        string  `json:"mode" binding:"required,oneof=add remove"`
		RuleID      string  `json:"rule_id"`
		Trigger     string  `json:"trigger"`
		ActionType  string  `json:"action_type"`
		ActionValue *string `json:"action_value"`
		Label       string  `json:"label"`
		RunNow      bool    `json:"run_now"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data automation tidak valid: " + err.Error()})
		return
	}

	rules := wsParseAutomationRules(list.AutomationRules)
	summary := ""

	if input.Mode == "remove" && input.RuleID != "" {
		filtered := make([]wsAutomationRule, 0, len(rules))
		for _, r := range rules {
			if r.ID != input.RuleID {
				filtered = append(filtered, r)
			}
		}
		rules = filtered
		summary = fmt.Sprintf(`Menghapus aturan Automation pada kolom "%s"`, list.Title)
	} else {
		lbl := strings.TrimSpace(input.Label)
		if lbl == "" {
			lbl = fmt.Sprintf("%s -> %s", input.Trigger, input.ActionType)
		}
		newRule := wsAutomationRule{
			ID:          "rule_" + wsRandomHex(4),
			Trigger:     input.Trigger,
			ActionType:  input.ActionType,
			ActionValue: input.ActionValue,
			Label:       lbl,
			Enabled:     true,
		}
		if input.Trigger == "daily_sort" || input.Trigger == "monday_sort" {
			filtered := make([]wsAutomationRule, 0, len(rules))
			for _, r := range rules {
				if r.Trigger != input.Trigger {
					filtered = append(filtered, r)
				}
			}
			rules = filtered
		}
		if input.RunNow && input.ActionType == "sort_by" && input.ActionValue != nil && *input.ActionValue != "" {
			wc.applySortCardsInList(wc.DB, list.ID, *input.ActionValue)
			td := time.Now().Format("2006-01-02")
			newRule.LastRunDate = &td
		}
		rules = append(rules, newRule)
		summary = fmt.Sprintf(`Menambahkan Automation pada kolom "%s": %s`, list.Title, newRule.Label)
	}

	wc.DB.Table("workspace_lists").Where("id = ?", list.ID).Update("automation_rules", wsMarshalJSON(rules, "[]"))

	userID := getWorkspaceUserID(c)
	wc.recordActivity(wc.DB, list.BoardID, userID, "UPDATE_LIST", "list", list.Title, summary,
		[]wsChangeItem{{Field: "automation_rules", Label: "Automation", Before: nil, After: summary}},
		&list.ID, nil)

	var board models.WorkspaceBoard
	wc.DB.First(&board, list.BoardID)
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Pengaturan Automation berhasil disimpan.",
		"data":    wc.formatBoardPayload(board, userID, wc.loadUserMap()),
	})
}

// POST /api/workspace/lists/:id/archive
func (wc *WorkspaceController) ArchiveList(c *gin.Context) {
	if wc.denyUnless(c, []string{"U", "D"}, "Akses ditolak: Anda tidak memiliki izin mengarsipkan kolom di Workspace.") {
		return
	}
	wc.detectSchema()
	if !wc.hasListExtCols {
		wc.DestroyList(c)
		return
	}
	listID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kolom tidak valid."})
		return
	}
	var list models.WorkspaceList
	if err := wc.DB.First(&list, listID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tidak ditemukan."})
		return
	}

	wc.DB.Table("workspace_lists").Where("id = ?", list.ID).Updates(map[string]interface{}{
		"is_archived": true,
		"is_pinned":   false,
	})

	userID := getWorkspaceUserID(c)
	wc.recordActivity(wc.DB, list.BoardID, userID, "UPDATE_LIST", "list", list.Title,
		fmt.Sprintf(`Mengarsipkan kolom "%s"`, list.Title),
		[]wsChangeItem{{Field: "is_archived", Label: "Arsip Kolom", Before: "Aktif", After: "Diarsipkan"}},
		&list.ID, nil)

	var board models.WorkspaceBoard
	wc.DB.First(&board, list.BoardID)
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf(`Kolom "%s" berhasil diarsipkan.`, list.Title),
		"data":    wc.formatBoardPayload(board, userID, wc.loadUserMap()),
	})
}

// POST /api/workspace/lists/:id/restore
func (wc *WorkspaceController) RestoreList(c *gin.Context) {
	if wc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin memulihkan kolom Workspace.") {
		return
	}
	listID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kolom tidak valid."})
		return
	}
	var list models.WorkspaceList
	if err := wc.DB.First(&list, listID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tidak ditemukan."})
		return
	}

	wc.detectSchema()
	if wc.hasListExtCols {
		wc.DB.Table("workspace_lists").Where("id = ?", list.ID).Update("is_archived", false)
	}

	var board models.WorkspaceBoard
	wc.DB.First(&board, list.BoardID)
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf(`Kolom "%s" berhasil dikembalikan ke papan.`, list.Title),
		"data":    wc.formatBoardPayload(board, getWorkspaceUserID(c), wc.loadUserMap()),
	})
}

// POST /api/workspace/lists/:id/archive-all-cards
func (wc *WorkspaceController) ArchiveAllCards(c *gin.Context) {
	if wc.denyUnless(c, []string{"U", "D"}, "Akses ditolak: Anda tidak memiliki izin mengarsipkan kartu di Workspace.") {
		return
	}
	wc.detectSchema()
	if !wc.hasCardArcCol {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Kolom is_archived belum tersedia di tabel workspace_cards."})
		return
	}
	listID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kolom tidak valid."})
		return
	}
	var list models.WorkspaceList
	if err := wc.DB.First(&list, listID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tidak ditemukan."})
		return
	}

	res := wc.DB.Table("workspace_cards").Where("list_id = ? AND is_archived = ?", list.ID, false).Update("is_archived", true)
	count := res.RowsAffected

	userID := getWorkspaceUserID(c)
	if count > 0 {
		wc.recordActivity(wc.DB, list.BoardID, userID, "UPDATE_LIST", "list", list.Title,
			fmt.Sprintf(`Mengarsipkan seluruh kartu (%d kartu) di kolom "%s"`, count, list.Title),
			[]wsChangeItem{{Field: "archive_cards", Label: "Arsip Semua Kartu", Before: fmt.Sprintf("%d kartu aktif", count), After: "Diarsipkan"}},
			&list.ID, nil)
	}

	msg := "Tidak ada kartu aktif di kolom ini."
	if count > 0 {
		msg = fmt.Sprintf(`%d kartu di kolom "%s" berhasil diarsipkan.`, count, list.Title)
	}
	var board models.WorkspaceBoard
	wc.DB.First(&board, list.BoardID)
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": msg,
		"data":    wc.formatBoardPayload(board, userID, wc.loadUserMap()),
	})
}

// POST /api/workspace/cards/:id/restore
func (wc *WorkspaceController) RestoreCard(c *gin.Context) {
	if wc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin memulihkan kartu Workspace.") {
		return
	}
	cardID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kartu tidak valid."})
		return
	}
	var card models.WorkspaceCard
	if err := wc.DB.First(&card, cardID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kartu tidak ditemukan."})
		return
	}

	wc.detectSchema()
	if wc.hasCardArcCol {
		wc.DB.Table("workspace_cards").Where("id = ?", card.ID).Update("is_archived", false)
	}

	var board models.WorkspaceBoard
	wc.DB.First(&board, card.BoardID)
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf(`Kartu "%s" berhasil dikembalikan.`, card.Title),
		"data":    wc.formatBoardPayload(board, getWorkspaceUserID(c), wc.loadUserMap()),
	})
}

// ==================== CARDS ====================

// POST /api/workspace/lists/:id/cards (Mendukung JSON & multipart/form-data)
func (wc *WorkspaceController) StoreCard(c *gin.Context) {
	if wc.denyUnless(c, []string{"C"}, "Akses ditolak: Anda tidak memiliki izin menambahkan kartu di Workspace.") {
		return
	}
	listID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kolom tidak valid."})
		return
	}
	var list models.WorkspaceList
	if err := wc.DB.First(&list, listID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tidak ditemukan."})
		return
	}

	var rawTitle, description, refCode, dueDate, rawLink, linkTitle string
	var labels []string
	var assigneeIDs []uint
	var uploadedFiles []*multipart.FileHeader

	ct := strings.ToLower(c.GetHeader("Content-Type"))
	if strings.Contains(ct, "multipart/form-data") {
		rawTitle = strings.TrimSpace(c.PostForm("title"))
		description = c.PostForm("description")
		refCode = strings.TrimSpace(c.PostForm("reference_code"))
		dueDate = strings.TrimSpace(c.PostForm("due_date"))
		rawLink = strings.TrimSpace(c.PostForm("link_url"))
		linkTitle = strings.TrimSpace(c.PostForm("link_title"))
		labels = c.PostFormArray("labels[]")
		if len(labels) == 0 {
			labels = c.PostFormArray("labels")
		}
		for _, s := range append(c.PostFormArray("assignee_ids[]"), c.PostFormArray("assignee_ids")...) {
			if v, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64); err == nil && v > 0 {
				assigneeIDs = append(assigneeIDs, uint(v))
			}
		}
		if form, err := c.MultipartForm(); err == nil && form != nil {
			uploadedFiles = append(uploadedFiles, form.File["files[]"]...)
			uploadedFiles = append(uploadedFiles, form.File["files"]...)
		}
	} else {
		var body struct {
			Title         string   `json:"title"`
			Description   string   `json:"description"`
			ReferenceCode string   `json:"reference_code"`
			DueDate       string   `json:"due_date"`
			Labels        []string `json:"labels"`
			AssigneeIDs   []uint   `json:"assignee_ids"`
			LinkURL       string   `json:"link_url"`
			LinkTitle     string   `json:"link_title"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format data kartu tidak valid: " + err.Error()})
			return
		}
		rawTitle = strings.TrimSpace(body.Title)
		description = body.Description
		refCode = strings.TrimSpace(body.ReferenceCode)
		dueDate = strings.TrimSpace(body.DueDate)
		rawLink = strings.TrimSpace(body.LinkURL)
		linkTitle = strings.TrimSpace(body.LinkTitle)
		labels = body.Labels
		assigneeIDs = body.AssigneeIDs
	}

	if rawLink == "" && wsIsLikelyURL(rawTitle) {
		rawLink = rawTitle
	}
	if rawTitle == "" {
		if rawLink != "" {
			norm := wsNormalizeURL(rawLink)
			if linkTitle != "" {
				rawTitle = linkTitle
			} else {
				rawTitle = wsDeriveLinkLabel(norm)
			}
		} else if len(uploadedFiles) > 0 {
			rawTitle = uploadedFiles[0].Filename
		} else {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Masukkan judul kartu, tautan/URL, atau lampirkan minimal 1 file."})
			return
		}
	}

	wc.detectSchema()
	userID := getWorkspaceUserID(c)
	var card models.WorkspaceCard

	err := wc.DB.Transaction(func(tx *gorm.DB) error {
		cQ := tx.Model(&models.WorkspaceCard{}).Where("list_id = ?", list.ID)
		if wc.hasCardArcCol {
			cQ = cQ.Where("is_archived = ?", false)
		}
		var count int64
		cQ.Count(&count)

		mQ := tx.Table("workspace_cards").Select("COALESCE(MAX(position), 0)").Where("list_id = ?", list.ID)
		if wc.hasCardArcCol {
			mQ = mQ.Where("is_archived = ?", false)
		}
		var maxPos int
		mQ.Scan(&maxPos)
		pos := 0
		if count > 0 {
			pos = maxPos + 1
		}

		var refPtr, duePtr *string
		if refCode != "" {
			refPtr = &refCode
		}
		if dueDate != "" {
			duePtr = &dueDate
		}
		if labels == nil {
			labels = []string{}
		}
		if assigneeIDs == nil {
			assigneeIDs = []uint{}
		}

		card = models.WorkspaceCard{
			BoardID:       list.BoardID,
			ListID:        list.ID,
			Title:         wsTruncate(rawTitle, 250),
			Description:   description,
			ReferenceCode: refPtr,
			DueDate:       duePtr,
			Labels:        wsMarshalJSON(labels, "[]"),
			AssigneeIDs:   wsMarshalJSON(assigneeIDs, "[]"),
			Position:      pos,
			CreatedBy:     userID,
		}
		if err := tx.Create(&card).Error; err != nil {
			return err
		}

		changes := []wsChangeItem{
			{Field: "list", Label: "Kolom", Before: nil, After: list.Title},
			{Field: "title", Label: "Judul Kartu", Before: nil, After: card.Title},
		}

		if rawLink != "" {
			normURL := wsNormalizeURL(rawLink)
			lbl := linkTitle
			if lbl == "" {
				lbl = wsDeriveLinkLabel(normURL)
			}
			tx.Create(&models.WorkspaceAttachment{
				CardID: card.ID, AttachmentType: "link", FileName: lbl, FilePath: normURL,
				Disk: "url", MimeType: "text/uri-list", FileSize: 0, IsImage: false, UploadedBy: userID,
			})
			changes = append(changes, wsChangeItem{Field: "link", Label: "Tautan / URL", Before: nil, After: fmt.Sprintf("%s (%s)", lbl, normURL)})
		}

		uploadedNames := []string{}
		for _, fh := range uploadedFiles {
			savedPath, err := wsSaveUploadedFile(c, fh)
			if err != nil {
				return err
			}
			mime := fh.Header.Get("Content-Type")
			if mime == "" {
				mime = "application/octet-stream"
			}
			isImg := strings.HasPrefix(strings.ToLower(mime), "image/")
			att := models.WorkspaceAttachment{
				CardID: card.ID, AttachmentType: "file", FileName: fh.Filename, FilePath: savedPath,
				Disk: "public", MimeType: mime, FileSize: fh.Size, IsImage: isImg, UploadedBy: userID,
			}
			if err := tx.Create(&att).Error; err != nil {
				return err
			}
			if isImg && card.CoverAttachmentID == nil {
				card.CoverAttachmentID = &att.ID
				tx.Table("workspace_cards").Where("id = ?", card.ID).Update("cover_attachment_id", att.ID)
			}
			uploadedNames = append(uploadedNames, fh.Filename)
		}
		if len(uploadedNames) > 0 {
			changes = append(changes, wsChangeItem{Field: "files", Label: "File Diunggah", Before: nil, After: strings.Join(uploadedNames, ", ")})
		}

		tx.Create(&models.WorkspaceComment{
			CardID:   card.ID,
			UserID:   userID,
			Body:     fmt.Sprintf(`Menambahkan kartu ini ke kolom "%s".`, list.Title),
			IsSystem: true,
		})

		wc.recordActivity(tx, list.BoardID, userID, "CREATE_CARD", "card", card.Title,
			fmt.Sprintf(`Menambahkan kartu "%s" ke kolom "%s"`, card.Title, list.Title),
			changes, &list.ID, &card.ID)

		wc.runCardAddedAutomations(tx, list, &card)
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menambahkan kartu: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Kartu berhasil ditambahkan.",
		"data":    wc.formatSingleCard(card.ID),
	})
}

// PUT /api/workspace/cards/:id
func (wc *WorkspaceController) UpdateCard(c *gin.Context) {
	if wc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengubah kartu di Workspace.") {
		return
	}
	cardID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kartu tidak valid."})
		return
	}
	var card models.WorkspaceCard
	if err := wc.DB.First(&card, cardID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kartu tidak ditemukan."})
		return
	}

	var rawBody map[string]json.RawMessage
	if err := c.ShouldBindJSON(&rawBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format JSON tidak valid."})
		return
	}

	updates := map[string]interface{}{}
	changes := []wsChangeItem{}
	summaryParts := []string{}

	if raw, ok := rawBody["title"]; ok {
		var v string
		if json.Unmarshal(raw, &v) == nil {
			v = strings.TrimSpace(v)
			if v != "" && v != card.Title {
				changes = append(changes, wsChangeItem{Field: "title", Label: "Judul Kartu", Before: card.Title, After: v})
				summaryParts = append(summaryParts, "judul")
				updates["title"] = v
				card.Title = v
			}
		}
	}
	if raw, ok := rawBody["description"]; ok {
		var v string
		_ = json.Unmarshal(raw, &v)
		if v != card.Description {
			b, a := "(kosong)", "(kosong)"
			if card.Description != "" {
				b = wsTruncate(card.Description, 160)
			}
			if v != "" {
				a = wsTruncate(v, 160)
			}
			changes = append(changes, wsChangeItem{Field: "description", Label: "Deskripsi & Catatan", Before: b, After: a})
			summaryParts = append(summaryParts, "deskripsi")
			updates["description"] = v
		}
	}
	if raw, ok := rawBody["reference_code"]; ok {
		var v *string
		_ = json.Unmarshal(raw, &v)
		oldV, newV := "", ""
		if card.ReferenceCode != nil {
			oldV = *card.ReferenceCode
		}
		if v != nil {
			newV = strings.TrimSpace(*v)
		}
		if oldV != newV {
			b, a := oldV, newV
			if b == "" {
				b = "(kosong)"
			}
			if a == "" {
				a = "(kosong)"
			}
			changes = append(changes, wsChangeItem{Field: "reference_code", Label: "Nomor Referensi ERP", Before: b, After: a})
			summaryParts = append(summaryParts, "nomor referensi")
			if newV == "" {
				updates["reference_code"] = nil
			} else {
				updates["reference_code"] = newV
			}
		}
	}
	if raw, ok := rawBody["due_date"]; ok {
		var v *string
		_ = json.Unmarshal(raw, &v)
		oldV, newV := "", ""
		if card.DueDate != nil {
			oldV = *card.DueDate
		}
		if v != nil {
			newV = strings.TrimSpace(*v)
		}
		if oldV != newV {
			b, a := oldV, newV
			if b == "" {
				b = "(tidak ada)"
			}
			if a == "" {
				a = "(dihapus)"
			}
			changes = append(changes, wsChangeItem{Field: "due_date", Label: "Tenggat Waktu", Before: b, After: a})
			summaryParts = append(summaryParts, "tenggat waktu")
			if newV == "" {
				updates["due_date"] = nil
			} else {
				updates["due_date"] = newV
			}
		}
	}
	if raw, ok := rawBody["is_completed"]; ok {
		var v bool
		if json.Unmarshal(raw, &v) == nil && v != card.IsCompleted {
			b, a := "Belum Selesai", "Selesai"
			if card.IsCompleted {
				b, a = "Selesai", "Belum Selesai"
			}
			changes = append(changes, wsChangeItem{Field: "is_completed", Label: "Status Selesai", Before: b, After: a})
			summaryParts = append(summaryParts, "status selesai")
			updates["is_completed"] = v
		}
	}
	if raw, ok := rawBody["labels"]; ok {
		var newLabels []string
		_ = json.Unmarshal(raw, &newLabels)
		if newLabels == nil {
			newLabels = []string{}
		}
		oldLabels := wsParseStringSlice(card.Labels)
		oldStr, newStr := strings.Join(oldLabels, ", "), strings.Join(newLabels, ", ")
		if oldStr != newStr {
			b, a := oldStr, newStr
			if b == "" {
				b = "(kosong)"
			}
			if a == "" {
				a = "(kosong)"
			}
			changes = append(changes, wsChangeItem{Field: "labels", Label: "Label Kategori", Before: b, After: a})
			summaryParts = append(summaryParts, "label")
			updates["labels"] = wsMarshalJSON(newLabels, "[]")
		}
	}
	if raw, ok := rawBody["assignee_ids"]; ok {
		var newIDs []uint
		_ = json.Unmarshal(raw, &newIDs)
		if newIDs == nil {
			newIDs = []uint{}
		}
		oldIDs := wsParseUintSlice(card.AssigneeIDs)
		if wsMarshalJSON(oldIDs, "[]") != wsMarshalJSON(newIDs, "[]") {
			userMap := wc.loadUserMap()
			mapNames := func(ids []uint) string {
				if len(ids) == 0 {
					return "(kosong)"
				}
				ns := make([]string, 0, len(ids))
				for _, id := range ids {
					if u, exists := userMap[id]; exists {
						ns = append(ns, displayUserName(&u, fmt.Sprintf("User #%d", id)))
					} else {
						ns = append(ns, fmt.Sprintf("User #%d", id))
					}
				}
				return strings.Join(ns, ", ")
			}
			changes = append(changes, wsChangeItem{Field: "assignee_ids", Label: "PIC / Anggota", Before: mapNames(oldIDs), After: mapNames(newIDs)})
			summaryParts = append(summaryParts, "anggota PIC")
			updates["assignee_ids"] = wsMarshalJSON(newIDs, "[]")
		}
	}
	if raw, ok := rawBody["cover_attachment_id"]; ok {
		var v *uint
		_ = json.Unmarshal(raw, &v)
		oldID, newID := uint(0), uint(0)
		if card.CoverAttachmentID != nil {
			oldID = *card.CoverAttachmentID
		}
		if v != nil {
			newID = *v
		}
		if oldID != newID {
			b, a := "Tanpa Cover", "Cover Dihapus"
			if oldID > 0 {
				b = "Ada Cover"
			}
			if newID > 0 {
				a = "Cover Diperbarui"
			}
			changes = append(changes, wsChangeItem{Field: "cover_attachment_id", Label: "Cover Kartu", Before: b, After: a})
			summaryParts = append(summaryParts, "cover kartu")
			updates["cover_attachment_id"] = v
		}
	}

	if len(updates) > 0 {
		wc.DB.Table("workspace_cards").Where("id = ?", card.ID).Updates(updates)
	}
	if len(changes) > 0 {
		wc.recordActivity(wc.DB, card.BoardID, getWorkspaceUserID(c), "UPDATE_CARD", "card", card.Title,
			fmt.Sprintf(`Mengubah %s pada kartu "%s"`, strings.Join(summaryParts, ", "), card.Title),
			changes, &card.ListID, &card.ID)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Perubahan kartu tersimpan.",
		"data":    wc.formatSingleCard(card.ID),
	})
}

// POST /api/workspace/cards/:id/move
func (wc *WorkspaceController) MoveCard(c *gin.Context) {
	if wc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin memindahkan kartu di Workspace.") {
		return
	}
	cardID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kartu tidak valid."})
		return
	}
	var input struct {
		TargetListID   uint `json:"target_list_id" binding:"required,gte=1"`
		TargetPosition int  `json:"target_position" binding:"gte=0"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data pemindahan kartu tidak valid."})
		return
	}

	var card models.WorkspaceCard
	if err := wc.DB.First(&card, cardID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kartu tidak ditemukan."})
		return
	}
	var targetList models.WorkspaceList
	if err := wc.DB.First(&targetList, input.TargetListID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kolom tujuan tidak ditemukan."})
		return
	}

	wc.detectSchema()
	oldListID, oldPos := card.ListID, card.Position
	userID := getWorkspaceUserID(c)

	_ = wc.DB.Transaction(func(tx *gorm.DB) error {
		if oldListID == targetList.ID {
			q := tx.Table("workspace_cards").Where("list_id = ? AND id != ?", targetList.ID, card.ID)
			if wc.hasCardArcCol {
				q = q.Where("is_archived = ?", false)
			}
			var sibIDs []uint
			q.Order("position ASC, id ASC").Pluck("id", &sibIDs)

			insertIdx := input.TargetPosition
			if insertIdx > len(sibIDs) {
				insertIdx = len(sibIDs)
			}
			ordered := append(append(append([]uint{}, sibIDs[:insertIdx]...), card.ID), sibIDs[insertIdx:]...)
			for idx, id := range ordered {
				tx.Table("workspace_cards").Where("id = ?", id).Update("position", idx)
			}

			if oldPos != insertIdx {
				wc.recordActivity(tx, targetList.BoardID, userID, "MOVE_CARD", "card", card.Title,
					fmt.Sprintf(`Mengubah urutan kartu "%s" di kolom "%s"`, card.Title, targetList.Title),
					[]wsChangeItem{{
						Field:  "position",
						Label:  fmt.Sprintf(`Posisi di "%s"`, targetList.Title),
						Before: fmt.Sprintf("Urutan #%d", oldPos+1),
						After:  fmt.Sprintf("Urutan #%d", insertIdx+1),
					}}, &targetList.ID, &card.ID)
			}
		} else {
			var oldList models.WorkspaceList
			tx.First(&oldList, oldListID)

			oldQ := tx.Table("workspace_cards").Where("list_id = ? AND id != ?", oldListID, card.ID)
			if wc.hasCardArcCol {
				oldQ = oldQ.Where("is_archived = ?", false)
			}
			var oldSibs []uint
			oldQ.Order("position ASC, id ASC").Pluck("id", &oldSibs)
			for idx, id := range oldSibs {
				tx.Table("workspace_cards").Where("id = ?", id).Update("position", idx)
			}

			newQ := tx.Table("workspace_cards").Where("list_id = ?", targetList.ID)
			if wc.hasCardArcCol {
				newQ = newQ.Where("is_archived = ?", false)
			}
			var newSibs []uint
			newQ.Order("position ASC, id ASC").Pluck("id", &newSibs)

			insertIdx := input.TargetPosition
			if insertIdx > len(newSibs) {
				insertIdx = len(newSibs)
			}
			ordered := append(append(append([]uint{}, newSibs[:insertIdx]...), card.ID), newSibs[insertIdx:]...)
			for idx, id := range ordered {
				tx.Table("workspace_cards").Where("id = ?", id).Updates(map[string]interface{}{
					"list_id":  targetList.ID,
					"board_id": targetList.BoardID,
					"position": idx,
				})
			}

			tx.First(&card, card.ID)
			wc.runCardAddedAutomations(tx, targetList, &card)

			fromName := "kolom lain"
			if oldList.Title != "" {
				fromName = oldList.Title
			}
			tx.Create(&models.WorkspaceComment{
				CardID:   card.ID,
				UserID:   userID,
				Body:     fmt.Sprintf(`Memindahkan kartu dari "%s" ke "%s".`, fromName, targetList.Title),
				IsSystem: true,
			})
			wc.recordActivity(tx, targetList.BoardID, userID, "MOVE_CARD", "card", card.Title,
				fmt.Sprintf(`Memindahkan kartu "%s" dari "%s" ke "%s"`, card.Title, fromName, targetList.Title),
				[]wsChangeItem{{Field: "list_id", Label: "Perpindahan Kolom", Before: fromName, After: targetList.Title}},
				&targetList.ID, &card.ID)
		}
		return nil
	})

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": wc.formatSingleCard(card.ID)})
}

// DELETE /api/workspace/cards/:id
func (wc *WorkspaceController) DestroyCard(c *gin.Context) {
	if wc.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin menghapus kartu di Workspace.") {
		return
	}
	cardID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kartu tidak valid."})
		return
	}
	var card models.WorkspaceCard
	if err := wc.DB.First(&card, cardID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kartu tidak ditemukan."})
		return
	}

	var list models.WorkspaceList
	wc.DB.Select("title").First(&list, card.ListID)
	listTitle := "-"
	if list.Title != "" {
		listTitle = list.Title
	}

	var atts []models.WorkspaceAttachment
	wc.DB.Where("card_id = ?", card.ID).Find(&atts)
	for _, att := range atts {
		wsDeleteLocalFile(att)
	}

	boardID, cardTitle := card.BoardID, card.Title
	wc.DB.Delete(&card)

	wc.recordActivity(wc.DB, boardID, getWorkspaceUserID(c), "DELETE_CARD", "card", cardTitle,
		fmt.Sprintf(`Menghapus kartu "%s" dari kolom "%s"`, cardTitle, listTitle),
		[]wsChangeItem{{Field: "card", Label: "Kartu Dihapus", Before: fmt.Sprintf("%s (Kolom: %s)", cardTitle, listTitle), After: nil}},
		nil, nil)

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Kartu berhasil dihapus."})
}

// ==================== ATTACHMENTS & LINKS ====================

// POST /api/workspace/cards/:id/attachments
func (wc *WorkspaceController) UploadAttachment(c *gin.Context) {
	if wc.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin mengunggah lampiran di Workspace.") {
		return
	}
	cardID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kartu tidak valid."})
		return
	}
	var card models.WorkspaceCard
	if err := wc.DB.First(&card, cardID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kartu tidak ditemukan."})
		return
	}

	form, err := c.MultipartForm()
	if err != nil || form == nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Lampiran file wajib diunggah."})
		return
	}
	files := append(form.File["files[]"], form.File["files"]...)
	if len(files) == 0 {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Pilih minimal 1 file untuk diunggah."})
		return
	}

	userID := getWorkspaceUserID(c)
	createdNames := []string{}

	err = wc.DB.Transaction(func(tx *gorm.DB) error {
		for _, fh := range files {
			savedPath, err := wsSaveUploadedFile(c, fh)
			if err != nil {
				return err
			}
			mime := fh.Header.Get("Content-Type")
			if mime == "" {
				mime = "application/octet-stream"
			}
			isImg := strings.HasPrefix(strings.ToLower(mime), "image/")
			att := models.WorkspaceAttachment{
				CardID: card.ID, AttachmentType: "file", FileName: fh.Filename, FilePath: savedPath,
				Disk: "public", MimeType: mime, FileSize: fh.Size, IsImage: isImg, UploadedBy: userID,
			}
			if err := tx.Create(&att).Error; err != nil {
				return err
			}
			if isImg && card.CoverAttachmentID == nil {
				card.CoverAttachmentID = &att.ID
				tx.Table("workspace_cards").Where("id = ?", card.ID).Update("cover_attachment_id", att.ID)
			}
			createdNames = append(createdNames, fh.Filename)
		}

		fileListText := strings.Join(createdNames, ", ")
		tx.Create(&models.WorkspaceComment{
			CardID: card.ID, UserID: userID, Body: "Mengunggah lampiran: " + fileListText, IsSystem: true,
		})
		wc.recordActivity(tx, card.BoardID, userID, "UPLOAD_FILE", "attachment", card.Title,
			fmt.Sprintf(`Mengunggah %d file ke kartu "%s"`, len(createdNames), card.Title),
			[]wsChangeItem{{Field: "attachments", Label: "File Diunggah", Before: nil, After: fileListText}},
			&card.ListID, &card.ID)
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengunggah file: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("%d file berhasil diunggah.", len(createdNames)),
		"data":    wc.formatSingleCard(card.ID),
	})
}

// POST /api/workspace/cards/:id/links
func (wc *WorkspaceController) StoreLinkAttachment(c *gin.Context) {
	if wc.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin menambahkan tautan di Workspace.") {
		return
	}
	cardID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kartu tidak valid."})
		return
	}
	var card models.WorkspaceCard
	if err := wc.DB.First(&card, cardID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kartu tidak ditemukan."})
		return
	}

	var input struct {
		URL   string `json:"url" binding:"required,max=2000"`
		Title string `json:"title" binding:"max=255"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "URL tautan wajib diisi."})
		return
	}

	normURL := wsNormalizeURL(input.URL)
	parsed, err := url.ParseRequestURI(normURL)
	if err != nil || parsed.Host == "" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"status": "error", "message": "Format tautan / URL tidak valid."})
		return
	}

	label := strings.TrimSpace(input.Title)
	if label == "" {
		label = wsDeriveLinkLabel(normURL)
	}
	userID := getWorkspaceUserID(c)

	err = wc.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&models.WorkspaceAttachment{
			CardID: card.ID, AttachmentType: "link", FileName: label, FilePath: normURL,
			Disk: "url", MimeType: "text/uri-list", FileSize: 0, IsImage: false, UploadedBy: userID,
		}).Error; err != nil {
			return err
		}
		tx.Create(&models.WorkspaceComment{
			CardID: card.ID, UserID: userID, Body: fmt.Sprintf("Menambahkan tautan: %s (%s)", label, normURL), IsSystem: true,
		})
		wc.recordActivity(tx, card.BoardID, userID, "ADD_LINK", "attachment", card.Title,
			fmt.Sprintf(`Menambahkan tautan "%s" ke kartu "%s"`, label, card.Title),
			[]wsChangeItem{{Field: "link", Label: "Tautan / URL", Before: nil, After: fmt.Sprintf("%s (%s)", label, normURL)}},
			&card.ListID, &card.ID)
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menambahkan tautan: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Tautan berhasil ditambahkan.",
		"data":    wc.formatSingleCard(card.ID),
	})
}

// DELETE /api/workspace/attachments/:id
func (wc *WorkspaceController) DestroyAttachment(c *gin.Context) {
	if wc.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin menghapus lampiran di Workspace.") {
		return
	}
	attID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID lampiran tidak valid."})
		return
	}
	var att models.WorkspaceAttachment
	if err := wc.DB.First(&att, attID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Lampiran tidak ditemukan."})
		return
	}
	var card models.WorkspaceCard
	if err := wc.DB.First(&card, att.CardID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kartu tidak ditemukan."})
		return
	}

	isLink := att.AttachmentType == "link" || att.Disk == "url"
	attName := att.FileName
	wsDeleteLocalFile(att)

	wasCover := card.CoverAttachmentID != nil && *card.CoverAttachmentID == att.ID
	wc.DB.Delete(&att)

	if wasCover {
		var nextImg models.WorkspaceAttachment
		if err := wc.DB.Where("card_id = ? AND is_image = ?", card.ID, true).Order("id DESC").First(&nextImg).Error; err == nil {
			wc.DB.Table("workspace_cards").Where("id = ?", card.ID).Update("cover_attachment_id", nextImg.ID)
		} else {
			wc.DB.Table("workspace_cards").Where("id = ?", card.ID).Update("cover_attachment_id", nil)
		}
	}

	kind, lbl := "file", "File Dihapus"
	if isLink {
		kind, lbl = "tautan", "Tautan Dihapus"
	}
	wc.recordActivity(wc.DB, card.BoardID, getWorkspaceUserID(c), "DELETE_ATTACHMENT", "attachment", card.Title,
		fmt.Sprintf(`Menghapus %s "%s" dari kartu "%s"`, kind, attName, card.Title),
		[]wsChangeItem{{Field: "attachments", Label: lbl, Before: attName, After: nil}},
		&card.ListID, &card.ID)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Lampiran berhasil dihapus.",
		"data":    wc.formatSingleCard(card.ID),
	})
}

// ==================== CHECKLISTS ====================

// POST /api/workspace/cards/:id/checklists
func (wc *WorkspaceController) StoreChecklist(c *gin.Context) {
	if wc.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin menambahkan checklist di Workspace.") {
		return
	}
	cardID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kartu tidak valid."})
		return
	}
	var card models.WorkspaceCard
	if err := wc.DB.First(&card, cardID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kartu tidak ditemukan."})
		return
	}

	var input struct {
		Title string `json:"title" binding:"required,max=255"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Judul checklist wajib diisi."})
		return
	}

	var count int64
	var maxPos int
	wc.DB.Model(&models.WorkspaceChecklist{}).Where("card_id = ?", card.ID).Count(&count)
	wc.DB.Table("workspace_checklists").Select("COALESCE(MAX(position), 0)").Where("card_id = ?", card.ID).Scan(&maxPos)
	pos := 0
	if count > 0 {
		pos = maxPos + 1
	}

	title := strings.TrimSpace(input.Title)
	wc.DB.Create(&models.WorkspaceChecklist{
		CardID: card.ID, Title: title, IsDone: false, Position: pos,
	})

	wc.recordActivity(wc.DB, card.BoardID, getWorkspaceUserID(c), "ADD_CHECKLIST", "checklist", card.Title,
		fmt.Sprintf(`Menambahkan checklist "%s" pada kartu "%s"`, title, card.Title),
		[]wsChangeItem{{Field: "checklist", Label: "Item Checklist", Before: nil, After: title}},
		&card.ListID, &card.ID)

	c.JSON(http.StatusCreated, gin.H{"status": "success", "data": wc.formatSingleCard(card.ID)})
}

// PUT /api/workspace/checklists/:id
func (wc *WorkspaceController) UpdateChecklist(c *gin.Context) {
	if wc.denyUnless(c, []string{"U"}, "Akses ditolak: Anda tidak memiliki izin mengubah checklist di Workspace.") {
		return
	}
	id, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID checklist tidak valid."})
		return
	}
	var item models.WorkspaceChecklist
	if err := wc.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Checklist tidak ditemukan."})
		return
	}

	var input struct {
		Title  *string `json:"title"`
		IsDone *bool   `json:"is_done"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Data checklist tidak valid."})
		return
	}

	oldDone := item.IsDone
	updates := map[string]interface{}{}
	if input.Title != nil && strings.TrimSpace(*input.Title) != "" {
		item.Title = strings.TrimSpace(*input.Title)
		updates["title"] = item.Title
	}
	if input.IsDone != nil {
		updates["is_done"] = *input.IsDone
	}
	if len(updates) > 0 {
		wc.DB.Model(&item).Updates(updates)
	}

	var card models.WorkspaceCard
	wc.DB.First(&card, item.CardID)

	if input.IsDone != nil && *input.IsDone != oldDone {
		verb, b, a := "Membatalkan centang", "Selesai", "Belum Selesai"
		if *input.IsDone {
			verb, b, a = "Mencentang", "Belum Selesai", "Selesai"
		}
		wc.recordActivity(wc.DB, card.BoardID, getWorkspaceUserID(c), "UPDATE_CHECKLIST", "checklist", card.Title,
			fmt.Sprintf(`%s checklist "%s" di kartu "%s"`, verb, item.Title, card.Title),
			[]wsChangeItem{{Field: "checklist", Label: "Checklist: " + item.Title, Before: b, After: a}},
			&card.ListID, &card.ID)
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": wc.formatSingleCard(card.ID)})
}

// DELETE /api/workspace/checklists/:id
func (wc *WorkspaceController) DestroyChecklist(c *gin.Context) {
	if wc.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin menghapus checklist di Workspace.") {
		return
	}
	id, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID checklist tidak valid."})
		return
	}
	var item models.WorkspaceChecklist
	if err := wc.DB.First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Checklist tidak ditemukan."})
		return
	}

	cardID, title := item.CardID, item.Title
	wc.DB.Delete(&item)

	var card models.WorkspaceCard
	wc.DB.First(&card, cardID)

	wc.recordActivity(wc.DB, card.BoardID, getWorkspaceUserID(c), "DELETE_CHECKLIST", "checklist", card.Title,
		fmt.Sprintf(`Menghapus checklist "%s" dari kartu "%s"`, title, card.Title),
		[]wsChangeItem{{Field: "checklist", Label: "Checklist Dihapus", Before: title, After: nil}},
		&card.ListID, &card.ID)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": wc.formatSingleCard(card.ID)})
}

// ==================== COMMENTS ====================

// POST /api/workspace/cards/:id/comments
func (wc *WorkspaceController) StoreComment(c *gin.Context) {
	if wc.denyUnless(c, []string{"C", "U"}, "Akses ditolak: Anda tidak memiliki izin menulis komentar di Workspace.") {
		return
	}
	cardID, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID kartu tidak valid."})
		return
	}
	var card models.WorkspaceCard
	if err := wc.DB.First(&card, cardID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kartu tidak ditemukan."})
		return
	}

	var input struct {
		Body string `json:"body" binding:"required,max=2000"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Isi komentar wajib diisi."})
		return
	}

	body := strings.TrimSpace(input.Body)
	userID := getWorkspaceUserID(c)
	wc.DB.Create(&models.WorkspaceComment{
		CardID: card.ID, UserID: userID, Body: body, IsSystem: false,
	})

	wc.recordActivity(wc.DB, card.BoardID, userID, "ADD_COMMENT", "comment", card.Title,
		fmt.Sprintf(`Menulis komentar pada kartu "%s"`, card.Title),
		[]wsChangeItem{{Field: "comment", Label: "Isi Komentar", Before: nil, After: wsTruncate(body, 200)}},
		&card.ListID, &card.ID)

	c.JSON(http.StatusCreated, gin.H{"status": "success", "data": wc.formatSingleCard(card.ID)})
}

// DELETE /api/workspace/comments/:id
func (wc *WorkspaceController) DestroyComment(c *gin.Context) {
	if wc.denyUnless(c, []string{"D"}, "Akses ditolak: Anda tidak memiliki izin menghapus komentar di Workspace.") {
		return
	}
	id, ok := parseUintParam(c, "id")
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID komentar tidak valid."})
		return
	}
	var comment models.WorkspaceComment
	if err := wc.DB.First(&comment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Komentar tidak ditemukan."})
		return
	}

	cardID, body := comment.CardID, comment.Body
	wc.DB.Delete(&comment)

	var card models.WorkspaceCard
	wc.DB.First(&card, cardID)

	wc.recordActivity(wc.DB, card.BoardID, getWorkspaceUserID(c), "DELETE_COMMENT", "comment", card.Title,
		fmt.Sprintf(`Menghapus komentar pada kartu "%s"`, card.Title),
		[]wsChangeItem{{Field: "comment", Label: "Komentar Dihapus", Before: wsTruncate(body, 160), After: nil}},
		&card.ListID, &card.ID)

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": wc.formatSingleCard(card.ID)})
}