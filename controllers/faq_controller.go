// // controllers/faq_controller.go
// package controllers

// import (
// 	"net/http"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type FAQController struct {
// 	DB *gorm.DB
// }

// type FAQInput struct {
// 	Category string `json:"category" binding:"required"`
// 	Question string `json:"question" binding:"required"`
// 	Answer   string `json:"answer" binding:"required"`
// }

// // GET /api/faqs
// func (fc *FAQController) GetFAQs(c *gin.Context) {
// 	var faqs []models.FAQ
// 	if err := fc.DB.Order("category asc, id desc").Find(&faqs).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data FAQ"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "data": faqs})
// }

// // POST /api/faqs
// func (fc *FAQController) CreateFAQ(c *gin.Context) {
// 	var input FAQInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
// 		return
// 	}

// 	faq := models.FAQ{
// 		Category: input.Category,
// 		Question: input.Question,
// 		Answer:   input.Answer,
// 	}

// 	if err := fc.DB.Create(&faq).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan FAQ"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "FAQ berhasil ditambahkan!"})
// }

// // DELETE /api/faqs/:id
// func (fc *FAQController) DeleteFAQ(c *gin.Context) {
// 	id := c.Param("id")
// 	if err := fc.DB.Delete(&models.FAQ{}, id).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus FAQ"})
// 		return
// 	}
// 	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "FAQ berhasil dihapus"})
// }

// // controllers/faq_controller.go
// package controllers

// import (
// 	"encoding/json"
// 	"fmt"
// 	"net/http"
// 	"net/url"
// 	"strings"
// 	"sync"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type FAQController struct {
// 	DB *gorm.DB
// }

// type FAQInput struct {
// 	Category string `json:"category" binding:"required,max=50"`
// 	Question string `json:"question" binding:"required"`
// 	Answer   string `json:"answer" binding:"required"`
// }

// type FAQResponseItem struct {
// 	ID          uint   `json:"id"`
// 	Category    string `json:"category"`
// 	Question    string `json:"question"`
// 	Answer      string `json:"answer"`
// 	RawCategory string `json:"raw_category"`
// 	RawQuestion string `json:"raw_question"`
// 	RawAnswer   string `json:"raw_answer"`
// }

// var (
// 	faqTranslateCache sync.Map
// 	faqHTTPClient     = &http.Client{Timeout: 4 * time.Second}
// )

// // Hanya Admin dan Direktur yang boleh menambah, mengubah, atau menghapus FAQ
// // func isFaqManager(c *gin.Context) bool {
// // 	roleVal, exists := c.Get("role")
// // 	if !exists || roleVal == nil {
// // 		return false
// // 	}
// // 	role := strings.TrimSpace(fmt.Sprint(roleVal))
// // 	return role == "Admin" || role == "Direktur"
// // }

// // Hanya Admin, Direktur, dan Developer yang boleh mengelola FAQ
// func isFaqManager(c *gin.Context) bool {
// 	roleVal, exists := c.Get("role")
// 	if !exists || roleVal == nil {
// 		return false
// 	}
// 	role := strings.TrimSpace(fmt.Sprint(roleVal))
// 	return role == "Admin" || role == "Direktur" || role == "Developer"
// }

// // Auto-translate ringan dari ID ke bahasa target (setara Stichoza\GoogleTranslate di Laravel)
// func translateIDTo(text, targetLocale string) string {
// 	trimmed := strings.TrimSpace(text)
// 	if trimmed == "" || targetLocale == "" || targetLocale == "id" {
// 		return text
// 	}

// 	cacheKey := targetLocale + "::" + trimmed
// 	if cached, ok := faqTranslateCache.Load(cacheKey); ok {
// 		return cached.(string)
// 	}

// 	endpoint := fmt.Sprintf(
// 		"https://translate.googleapis.com/translate_a/single?client=gtx&sl=id&tl=%s&dt=t&q=%s",
// 		url.QueryEscape(targetLocale),
// 		url.QueryEscape(trimmed),
// 	)

// 	resp, err := faqHTTPClient.Get(endpoint)
// 	if err != nil {
// 		return text
// 	}
// 	defer resp.Body.Close()

// 	if resp.StatusCode != http.StatusOK {
// 		return text
// 	}

// 	var parsed []interface{}
// 	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil || len(parsed) == 0 {
// 		return text
// 	}

// 	sentences, ok := parsed[0].([]interface{})
// 	if !ok {
// 		return text
// 	}

// 	var builder strings.Builder
// 	for _, s := range sentences {
// 		parts, ok := s.([]interface{})
// 		if !ok || len(parts) == 0 {
// 			continue
// 		}
// 		if translatedPart, ok := parts[0].(string); ok {
// 			builder.WriteString(translatedPart)
// 		}
// 	}

// 	result := strings.TrimSpace(builder.String())
// 	if result == "" {
// 		return text
// 	}

// 	faqTranslateCache.Store(cacheKey, result)
// 	return result
// }

// // GET /api/faqs?locale=id|en
// func (fc *FAQController) GetFAQs(c *gin.Context) {
// 	var faqs []models.FAQ
// 	if err := fc.DB.Order("category ASC, id DESC").Find(&faqs).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data FAQ: " + err.Error()})
// 		return
// 	}

// 	locale := strings.ToLower(strings.TrimSpace(c.DefaultQuery("locale", "id")))
// 	if locale == "" {
// 		locale = "id"
// 	}

// 	items := make([]FAQResponseItem, 0, len(faqs))
// 	for _, faq := range faqs {
// 		item := FAQResponseItem{
// 			ID:          faq.ID,
// 			Category:    faq.Category,
// 			Question:    faq.Question,
// 			Answer:      faq.Answer,
// 			RawCategory: faq.Category,
// 			RawQuestion: faq.Question,
// 			RawAnswer:   faq.Answer,
// 		}

// 		// Jika bukan 'id', lakukan auto-translate on-the-fly seperti FaqController.php
// 		if locale != "id" {
// 			item.Category = translateIDTo(faq.Category, locale)
// 			item.Question = translateIDTo(faq.Question, locale)
// 			item.Answer = translateIDTo(faq.Answer, locale)
// 		}

// 		items = append(items, item)
// 	}

// 	// c.JSON(http.StatusOK, gin.H{
// 	// 	"status": "success",
// 	// 	"locale": locale,
// 	// 	"data":   items,
// 	// })

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data": gin.H{
// 			"locale": locale,
// 			"faqs":   items,
// 			"permissions": gin.H{
// 				"can_manage": isFaqManager(c),
// 			},
// 		},
// 	})
// }

// // POST /api/faqs
// func (fc *FAQController) CreateFAQ(c *gin.Context) {
// 	if !isFaqManager(c) {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak: Hanya Admin atau Direktur yang dapat menambahkan FAQ."})
// 		return
// 	}

// 	var input FAQInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	faq := models.FAQ{
// 		Category: strings.TrimSpace(input.Category),
// 		Question: strings.TrimSpace(input.Question),
// 		Answer:   strings.TrimSpace(input.Answer),
// 	}

// 	if err := fc.DB.Create(&faq).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan FAQ."})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{
// 		"status":  "success",
// 		"message": "FAQ berhasil ditambahkan!",
// 		"data":    faq,
// 	})
// }

// // PUT /api/faqs/:id
// func (fc *FAQController) UpdateFAQ(c *gin.Context) {
// 	if !isFaqManager(c) {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak: Hanya Admin atau Direktur yang dapat memperbarui FAQ."})
// 		return
// 	}

// 	id := c.Param("id")
// 	var faq models.FAQ
// 	if err := fc.DB.First(&faq, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Data FAQ tidak ditemukan."})
// 		return
// 	}

// 	var input FAQInput
// 	if err := c.ShouldBindJSON(&input); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
// 		return
// 	}

// 	faq.Category = strings.TrimSpace(input.Category)
// 	faq.Question = strings.TrimSpace(input.Question)
// 	faq.Answer = strings.TrimSpace(input.Answer)

// 	if err := fc.DB.Save(&faq).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate FAQ."})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "FAQ berhasil diperbarui!",
// 		"data":    faq,
// 	})
// }

// // DELETE /api/faqs/:id
// func (fc *FAQController) DeleteFAQ(c *gin.Context) {
// 	if !isFaqManager(c) {
// 		c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak: Hanya Admin atau Direktur yang dapat menghapus FAQ."})
// 		return
// 	}

// 	id := c.Param("id")
// 	var faq models.FAQ
// 	if err := fc.DB.First(&faq, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Data FAQ tidak ditemukan."})
// 		return
// 	}

// 	if err := fc.DB.Delete(&faq).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus FAQ."})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"status":  "success",
// 		"message": "FAQ berhasil dihapus!",
// 	})
// }

// controllers/faq_controller.go
package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"accounting-be/models"
)

type FAQController struct {
	DB *gorm.DB
}

type FAQInput struct {
	Category string `json:"category" binding:"required,max=50"`
	Question string `json:"question" binding:"required"`
	Answer   string `json:"answer" binding:"required"`
}

type FAQResponseItem struct {
	ID          uint   `json:"id"`
	Category    string `json:"category"`
	Question    string `json:"question"`
	Answer      string `json:"answer"`
	RawCategory string `json:"raw_category"`
	RawQuestion string `json:"raw_question"`
	RawAnswer   string `json:"raw_answer"`
}

var (
	faqTranslateCache sync.Map
	faqHTTPClient     = &http.Client{Timeout: 4 * time.Second}
)

// Hanya Admin, Direktur, dan Developer yang boleh mengelola FAQ
func isFaqManager(c *gin.Context) bool {
	roleVal, exists := c.Get("role")
	if !exists || roleVal == nil {
		return false
	}
	role := strings.TrimSpace(fmt.Sprint(roleVal))
	return role == "Admin" || role == "Direktur" || role == "Developer"
}

// Auto-translate ringan dari ID ke bahasa target (setara Stichoza\GoogleTranslate di Laravel)
func translateIDTo(text, targetLocale string) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || targetLocale == "" || targetLocale == "id" {
		return text
	}

	cacheKey := targetLocale + "::" + trimmed
	if cached, ok := faqTranslateCache.Load(cacheKey); ok {
		return cached.(string)
	}

	endpoint := fmt.Sprintf(
		"https://translate.googleapis.com/translate_a/single?client=gtx&sl=id&tl=%s&dt=t&q=%s",
		url.QueryEscape(targetLocale),
		url.QueryEscape(trimmed),
	)

	resp, err := faqHTTPClient.Get(endpoint)
	if err != nil {
		return text
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return text
	}

	var parsed []interface{}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil || len(parsed) == 0 {
		return text
	}

	sentences, ok := parsed[0].([]interface{})
	if !ok {
		return text
	}

	var builder strings.Builder
	for _, s := range sentences {
		parts, ok := s.([]interface{})
		if !ok || len(parts) == 0 {
			continue
		}
		if translatedPart, ok := parts[0].(string); ok {
			builder.WriteString(translatedPart)
		}
	}

	result := strings.TrimSpace(builder.String())
	if result == "" {
		return text
	}

	faqTranslateCache.Store(cacheKey, result)
	return result
}

// GET /api/faqs?locale=id|en
func (fc *FAQController) GetFAQs(c *gin.Context) {
	var faqs []models.FAQ
	if err := fc.DB.Order("category ASC, id DESC").Find(&faqs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data FAQ: " + err.Error()})
		return
	}

	locale := strings.ToLower(strings.TrimSpace(c.DefaultQuery("locale", "id")))
	if locale == "" {
		locale = "id"
	}

	items := make([]FAQResponseItem, 0, len(faqs))
	for _, faq := range faqs {
		item := FAQResponseItem{
			ID:          faq.ID,
			Category:    faq.Category,
			Question:    faq.Question,
			Answer:      faq.Answer,
			RawCategory: faq.Category,
			RawQuestion: faq.Question,
			RawAnswer:   faq.Answer,
		}

		// Jika bukan 'id', lakukan auto-translate on-the-fly seperti FaqController.php
		if locale != "id" {
			item.Category = translateIDTo(faq.Category, locale)
			item.Question = translateIDTo(faq.Question, locale)
			item.Answer = translateIDTo(faq.Answer, locale)
		}

		items = append(items, item)
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"locale": locale,
			"faqs":   items,
			"permissions": gin.H{
				"can_manage": isFaqManager(c),
			},
		},
	})
}

// POST /api/faqs
func (fc *FAQController) CreateFAQ(c *gin.Context) {
	if !isFaqManager(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak: Hanya Admin atau Direktur yang dapat menambahkan FAQ."})
		return
	}

	var input FAQInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	faq := models.FAQ{
		Category: strings.TrimSpace(input.Category),
		Question: strings.TrimSpace(input.Question),
		Answer:   strings.TrimSpace(input.Answer),
	}

	if err := fc.DB.Create(&faq).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan FAQ."})
		return
	}

	_ = RecordAuditLog(fc.DB, c, AuditLogParams{
		Action:      "TAMBAH",
		Module:      "FAQ",
		TableName:   "faqs",
		Description: fmt.Sprintf("Menambahkan FAQ baru [%s]: %s", faq.Category, faq.Question),
		NewData: map[string]interface{}{
			"id":       faq.ID,
			"category": faq.Category,
			"question": faq.Question,
			"answer":   faq.Answer,
		},
	})

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "FAQ berhasil ditambahkan!",
		"data":    faq,
	})
}

// PUT /api/faqs/:id
func (fc *FAQController) UpdateFAQ(c *gin.Context) {
	if !isFaqManager(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak: Hanya Admin atau Direktur yang dapat memperbarui FAQ."})
		return
	}

	id := c.Param("id")
	var faq models.FAQ
	if err := fc.DB.First(&faq, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data FAQ tidak ditemukan."})
		return
	}

	oldSnapshot := map[string]interface{}{
		"id":       faq.ID,
		"category": faq.Category,
		"question": faq.Question,
		"answer":   faq.Answer,
	}

	var input FAQInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid: " + err.Error()})
		return
	}

	faq.Category = strings.TrimSpace(input.Category)
	faq.Question = strings.TrimSpace(input.Question)
	faq.Answer = strings.TrimSpace(input.Answer)

	if err := fc.DB.Save(&faq).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengupdate FAQ."})
		return
	}

	_ = RecordAuditLog(fc.DB, c, AuditLogParams{
		Action:      "UBAH",
		Module:      "FAQ",
		TableName:   "faqs",
		Description: fmt.Sprintf("Memperbarui FAQ #%d [%s]: %s", faq.ID, faq.Category, faq.Question),
		OldData:     oldSnapshot,
		NewData: map[string]interface{}{
			"id":       faq.ID,
			"category": faq.Category,
			"question": faq.Question,
			"answer":   faq.Answer,
		},
	})

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "FAQ berhasil diperbarui!",
		"data":    faq,
	})
}

// DELETE /api/faqs/:id
func (fc *FAQController) DeleteFAQ(c *gin.Context) {
	if !isFaqManager(c) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak: Hanya Admin atau Direktur yang dapat menghapus FAQ."})
		return
	}

	id := c.Param("id")
	var faq models.FAQ
	if err := fc.DB.First(&faq, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data FAQ tidak ditemukan."})
		return
	}

	oldSnapshot := map[string]interface{}{
		"id":       faq.ID,
		"category": faq.Category,
		"question": faq.Question,
		"answer":   faq.Answer,
	}

	if err := fc.DB.Delete(&faq).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus FAQ."})
		return
	}

	_ = RecordAuditLog(fc.DB, c, AuditLogParams{
		Action:      "HAPUS",
		Module:      "FAQ",
		TableName:   "faqs",
		Description: fmt.Sprintf("Menghapus FAQ #%d [%s]: %s", faq.ID, faq.Category, faq.Question),
		OldData:     oldSnapshot,
	})

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "FAQ berhasil dihapus!",
	})
}