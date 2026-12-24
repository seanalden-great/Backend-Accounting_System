// // controllers/approval_controller.go
// package controllers

// import (
// 	"fmt"
// 	"net/http"
// 	"sort"

// 	"github.com/gin-gonic/gin"
// 	"gorm.io/gorm"

// 	"accounting-be/models"
// )

// type ApprovalController struct {
// 	DB *gorm.DB
// }

// type PendingDocument struct {
// 	ID          uint    `json:"id"`
// 	Key         string  `json:"key"`
// 	Type        string  `json:"type"` // "sale" atau "purchase"
// 	DocType     string  `json:"doc_type"`
// 	Date        string  `json:"date"`
// 	ReferenceNo string  `json:"reference_no"`
// 	Person      string  `json:"person"`
// 	Amount      float64 `json:"amount"`
// 	ApproveURL  string  `json:"approve_url"`
// 	RejectURL   string  `json:"reject_url"`
// }

// // GET /api/approvals
// func (ac *ApprovalController) GetPendingApprovals(c *gin.Context) {
// 	var sales []models.Sale
// 	ac.DB.Preload("Contact").
// 		Where("status = ?", "Menunggu Persetujuan").
// 		Find(&sales)

// 	var purchases []models.Purchase
// 	ac.DB.Preload("Contact").
// 		Where("status = ?", "Menunggu Persetujuan").
// 		Find(&purchases)

// 	pendingDocs := make([]PendingDocument, 0, len(sales)+len(purchases))

// 	for _, s := range sales {
// 		person := s.Contact.Name
// 		if person == "" {
// 			person = "Pelanggan Umum"
// 		}
// 		pendingDocs = append(pendingDocs, PendingDocument{
// 			ID:          s.ID,
// 			Key:         fmt.Sprintf("sale-%d", s.ID),
// 			Type:        "sale",
// 			DocType:     "Pesanan Penjualan (SO)",
// 			Date:        s.Date.Format("2006-01-02"),
// 			ReferenceNo: s.ReferenceNo,
// 			Person:      person,
// 			Amount:      s.Total,
// 			ApproveURL:  fmt.Sprintf("/sales/%d/approve", s.ID),
// 			RejectURL:   fmt.Sprintf("/sales/%d/reject", s.ID),
// 		})
// 	}

// 	for _, p := range purchases {
// 		person := p.Contact.Name
// 		if person == "" {
// 			person = "Pemasok Umum"
// 		}
// 		pendingDocs = append(pendingDocs, PendingDocument{
// 			ID:          p.ID,
// 			Key:         fmt.Sprintf("purchase-%d", p.ID),
// 			Type:        "purchase",
// 			DocType:     "Pesanan Pembelian (PO)",
// 			Date:        p.Date.Format("2006-01-02"),
// 			ReferenceNo: p.ReferenceNo,
// 			Person:      person,
// 			Amount:      p.Total,
// 			ApproveURL:  fmt.Sprintf("/purchases/%d/approve", p.ID),
// 			RejectURL:   fmt.Sprintf("/purchases/%d/reject", p.ID),
// 		})
// 	}

// 	// Urutkan dari tanggal paling lampau (ascending)
// 	sort.Slice(pendingDocs, func(i, j int) bool {
// 		return pendingDocs[i].Date < pendingDocs[j].Date
// 	})

// 	c.JSON(http.StatusOK, gin.H{
// 		"status": "success",
// 		"data":   pendingDocs,
// 	})
// }

// controllers/approval_controller.go
package controllers

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"accounting-be/models"
)

type ApprovalController struct {
	DB *gorm.DB
}

type ApprovalItemDTO struct {
	ProductSKU  string  `json:"product_sku"`
	ProductName string  `json:"product_name"`
	Quantity    int     `json:"quantity"`
	Unit        string  `json:"unit"`
	Price       float64 `json:"price"`
	Discount    float64 `json:"discount"`
	SubTotal    float64 `json:"sub_total"`
}

type PendingDocument struct {
	ID              uint              `json:"id"`
	Key             string            `json:"key"`
	Type            string            `json:"type"`   // Kompatibel dengan React/Flutter lama
	Module          string            `json:"module"` // Sama dengan Laravel ("sale" | "purchase")
	DocType         string            `json:"doc_type"`
	ReferenceNo     string            `json:"reference_no"`
	Date            string            `json:"date"`
	DueDate         string            `json:"due_date"`
	Person          string            `json:"person"`
	Amount          float64           `json:"amount"`
	Status          string            `json:"status"`
	Notes           string            `json:"notes"`
	Icon            string            `json:"icon"`
	ApproveURL      string            `json:"approve_url"`
	RejectURL       string            `json:"reject_url"`
	ApproveEndpoint string            `json:"approve_endpoint"`
	RejectEndpoint  string            `json:"reject_endpoint"`
	Items           []ApprovalItemDTO `json:"items"`
}

type approvalDocRow struct {
	ID          uint
	ReferenceNo string
	Date        string
	DueDate     string
	Total       float64
	Status      string
	Notes       string
	ContactName string
}

type approvalItemRow struct {
	ParentID    uint
	ProductSKU  string
	Quantity    int
	Price       float64
	Discount    float64
	SubTotal    float64
	ProductName string
	ProductUnit string
}

var allowedApproverRoles = map[string]bool{
	"Direktur":  true,
	"Admin":     true,
	"Developer": true,
	"HEAD/SPV":  true,
}

func (ac *ApprovalController) getApproverInfo(c *gin.Context) (role string, name string) {
	if uVal, exists := c.Get("user"); exists {
		switch u := uVal.(type) {
		case models.User:
			role = u.Role
			name = strings.TrimSpace(u.FullName)
			if name == "" {
				name = strings.TrimSpace(u.Name)
			}
			return role, name
		case *models.User:
			if u != nil {
				role = u.Role
				name = strings.TrimSpace(u.FullName)
				if name == "" {
					name = strings.TrimSpace(u.Name)
				}
				return role, name
			}
		}
	}

	if r, exists := c.Get("role"); exists {
		role = fmt.Sprint(r)
	}
	if uidVal, exists := c.Get("user_id"); exists {
		var u models.User
		if err := ac.DB.Select("role, full_name, name").Where("id = ?", uidVal).First(&u).Error; err == nil {
			if role == "" {
				role = u.Role
			}
			name = strings.TrimSpace(u.FullName)
			if name == "" {
				name = strings.TrimSpace(u.Name)
			}
		}
	}

	if name == "" {
		name = "System"
	}
	return role, name
}

// GET /api/approvals
func (ac *ApprovalController) GetPendingApprovals(c *gin.Context) {
	// 1. Tarik SO menunggu persetujuan dengan 1 query JOIN
	var salesRaw []approvalDocRow
	if err := ac.DB.Raw(`
		SELECT
			sales.id,
			COALESCE(sales.reference_no, '') AS reference_no,
			COALESCE(DATE_FORMAT(sales.date, '%Y-%m-%d'), '') AS date,
			COALESCE(DATE_FORMAT(sales.due_date, '%Y-%m-%d'), '') AS due_date,
			COALESCE(sales.total, 0) AS total,
			COALESCE(sales.status, '') AS status,
			COALESCE(sales.notes, '') AS notes,
			COALESCE(contacts.name, '') AS contact_name
		FROM sales
		LEFT JOIN contacts ON sales.contact_id = contacts.id
		WHERE sales.status = ?
		ORDER BY sales.date ASC
	`, "Menunggu Persetujuan").Scan(&salesRaw).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Gagal mengambil data persetujuan SO",
		})
		return
	}

	// 2. Tarik PO menunggu persetujuan dengan 1 query JOIN
	var purchasesRaw []approvalDocRow
	if err := ac.DB.Raw(`
		SELECT
			purchases.id,
			COALESCE(purchases.reference_no, '') AS reference_no,
			COALESCE(DATE_FORMAT(purchases.date, '%Y-%m-%d'), '') AS date,
			COALESCE(DATE_FORMAT(purchases.due_date, '%Y-%m-%d'), '') AS due_date,
			COALESCE(purchases.total, 0) AS total,
			COALESCE(purchases.status, '') AS status,
			COALESCE(purchases.notes, '') AS notes,
			COALESCE(contacts.name, '') AS contact_name
		FROM purchases
		LEFT JOIN contacts ON purchases.contact_id = contacts.id
		WHERE purchases.status = ?
		ORDER BY purchases.date ASC
	`, "Menunggu Persetujuan").Scan(&purchasesRaw).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Gagal mengambil data persetujuan PO",
		})
		return
	}

	// 3. Batch load item HANYA jika ada dokumen pending
	saleItemsMap := make(map[uint][]ApprovalItemDTO)
	if len(salesRaw) > 0 {
		saleIDs := make([]uint, 0, len(salesRaw))
		for _, s := range salesRaw {
			saleIDs = append(saleIDs, s.ID)
		}

		var rows []approvalItemRow
		ac.DB.Raw(`
			SELECT
				sale_items.sale_id AS parent_id,
				COALESCE(sale_items.product_sku, '') AS product_sku,
				COALESCE(sale_items.quantity, 0) AS quantity,
				COALESCE(sale_items.price, 0) AS price,
				COALESCE(sale_items.discount, 0) AS discount,
				COALESCE(sale_items.sub_total, 0) AS sub_total,
				COALESCE(products.name, '') AS product_name,
				COALESCE(products.unit, '') AS product_unit
			FROM sale_items
			LEFT JOIN products ON sale_items.product_sku = products.sku
			WHERE sale_items.sale_id IN ?
		`, saleIDs).Scan(&rows)

		for _, r := range rows {
			pName := r.ProductName
			if pName == "" {
				pName = r.ProductSKU
			}
			unit := r.ProductUnit
			if unit == "" {
				unit = "Unit"
			}
			saleItemsMap[r.ParentID] = append(saleItemsMap[r.ParentID], ApprovalItemDTO{
				ProductSKU:  r.ProductSKU,
				ProductName: pName,
				Quantity:    r.Quantity,
				Unit:        unit,
				Price:       r.Price,
				Discount:    r.Discount,
				SubTotal:    r.SubTotal,
			})
		}
	}

	purchaseItemsMap := make(map[uint][]ApprovalItemDTO)
	if len(purchasesRaw) > 0 {
		purchaseIDs := make([]uint, 0, len(purchasesRaw))
		for _, p := range purchasesRaw {
			purchaseIDs = append(purchaseIDs, p.ID)
		}

		var rows []approvalItemRow
		ac.DB.Raw(`
			SELECT
				purchase_items.purchase_id AS parent_id,
				COALESCE(purchase_items.product_sku, '') AS product_sku,
				COALESCE(purchase_items.quantity, 0) AS quantity,
				COALESCE(purchase_items.price, 0) AS price,
				COALESCE(purchase_items.discount, 0) AS discount,
				COALESCE(purchase_items.sub_total, 0) AS sub_total,
				COALESCE(products.name, '') AS product_name,
				COALESCE(products.unit, '') AS product_unit
			FROM purchase_items
			LEFT JOIN products ON purchase_items.product_sku = products.sku
			WHERE purchase_items.purchase_id IN ?
		`, purchaseIDs).Scan(&rows)

		for _, r := range rows {
			pName := r.ProductName
			if pName == "" {
				pName = r.ProductSKU
			}
			unit := r.ProductUnit
			if unit == "" {
				unit = "Unit"
			}
			purchaseItemsMap[r.ParentID] = append(purchaseItemsMap[r.ParentID], ApprovalItemDTO{
				ProductSKU:  r.ProductSKU,
				ProductName: pName,
				Quantity:    r.Quantity,
				Unit:        unit,
				Price:       r.Price,
				Discount:    r.Discount,
				SubTotal:    r.SubTotal,
			})
		}
	}

	pendingDocs := make([]PendingDocument, 0, len(salesRaw)+len(purchasesRaw))

	for _, s := range salesRaw {
		refNo := s.ReferenceNo
		if refNo == "" {
			refNo = fmt.Sprintf("SO #%d", s.ID)
		}
		person := s.ContactName
		if person == "" {
			person = "Pelanggan Umum"
		}
		items := saleItemsMap[s.ID]
		if items == nil {
			items = []ApprovalItemDTO{}
		}
		approveEP := fmt.Sprintf("/approvals/sale/%d/approve", s.ID)
		rejectEP := fmt.Sprintf("/approvals/sale/%d/reject", s.ID)

		pendingDocs = append(pendingDocs, PendingDocument{
			ID:              s.ID,
			Key:             fmt.Sprintf("sale-%d", s.ID),
			Type:            "sale",
			Module:          "sale",
			DocType:         "Pesanan Penjualan (SO)",
			ReferenceNo:     refNo,
			Date:            s.Date,
			DueDate:         s.DueDate,
			Person:          person,
			Amount:          s.Total,
			Status:          s.Status,
			Notes:           s.Notes,
			Icon:            "shopping-bag",
			ApproveURL:      approveEP,
			RejectURL:       rejectEP,
			ApproveEndpoint: approveEP,
			RejectEndpoint:  rejectEP,
			Items:           items,
		})
	}

	for _, p := range purchasesRaw {
		refNo := p.ReferenceNo
		if refNo == "" {
			refNo = fmt.Sprintf("PO #%d", p.ID)
		}
		person := p.ContactName
		if person == "" {
			person = "Pemasok Umum"
		}
		items := purchaseItemsMap[p.ID]
		if items == nil {
			items = []ApprovalItemDTO{}
		}
		approveEP := fmt.Sprintf("/approvals/purchase/%d/approve", p.ID)
		rejectEP := fmt.Sprintf("/approvals/purchase/%d/reject", p.ID)

		pendingDocs = append(pendingDocs, PendingDocument{
			ID:              p.ID,
			Key:             fmt.Sprintf("purchase-%d", p.ID),
			Type:            "purchase",
			Module:          "purchase",
			DocType:         "Pesanan Pembelian (PO)",
			ReferenceNo:     refNo,
			Date:            p.Date,
			DueDate:         p.DueDate,
			Person:          person,
			Amount:          p.Total,
			Status:          p.Status,
			Notes:           p.Notes,
			Icon:            "shopping-cart",
			ApproveURL:      approveEP,
			RejectURL:       rejectEP,
			ApproveEndpoint: approveEP,
			RejectEndpoint:  rejectEP,
			Items:           items,
		})
	}

	// Urutkan dari tanggal paling lampau (ascending)
	sort.Slice(pendingDocs, func(i, j int) bool {
		return pendingDocs[i].Date < pendingDocs[j].Date
	})

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   pendingDocs,
		"summary": gin.H{
			"total":           len(pendingDocs),
			"sales_count":     len(salesRaw),
			"purchases_count": len(purchasesRaw),
		},
	})
}

// POST /api/approvals/:type/:id/approve
func (ac *ApprovalController) Approve(c *gin.Context) {
	ac.processDecision(c, true)
}

// POST /api/approvals/:type/:id/reject
func (ac *ApprovalController) Reject(c *gin.Context) {
	ac.processDecision(c, false)
}

func (ac *ApprovalController) processDecision(c *gin.Context, isApprove bool) {
	role, approverName := ac.getApproverInfo(c)
	if !allowedApproverRoles[role] {
		actionText := "menolak"
		if isApprove {
			actionText = "menyetujui"
		}
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": fmt.Sprintf("Akses Ditolak! Hanya Direktur, Admin, atau HEAD/SPV yang berhak %s dokumen ini.", actionText),
		})
		return
	}

	docType := strings.ToLower(strings.TrimSpace(c.Param("type")))
	if docType != "sale" && docType != "purchase" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": "Tipe dokumen tidak valid.",
		})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "ID dokumen tidak valid.",
		})
		return
	}

	wib := time.FixedZone("WIB", 7*3600)
	nowStr := time.Now().In(wib).Format("02/01/2006 15:04")

	newStatus := "Ditolak"
	stampTag := "[DITOLAK]"
	if isApprove {
		newStatus = "Pesanan"
		stampTag = "[DISETUJUI]"
	}

	if docType == "sale" {
		var doc models.Sale
		if err := ac.DB.First(&doc, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"status":  "error",
				"message": "Dokumen Pesanan Penjualan (SO) tidak ditemukan.",
			})
			return
		}
		if doc.Status != "Menunggu Persetujuan" {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"status":  "error",
				"message": "Dokumen tidak dalam status Menunggu Persetujuan.",
			})
			return
		}

		newNotes := strings.TrimSpace(fmt.Sprintf("%s\n%s Oleh: %s (%s)", doc.Notes, stampTag, approverName, nowStr))
		if err := ac.DB.Model(&doc).Updates(map[string]interface{}{
			"status": newStatus,
			"notes":  newNotes,
		}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Gagal memperbarui status Pesanan Penjualan (SO).",
			})
			return
		}

		msg := "Pesanan Penjualan (SO) telah DITOLAK secara permanen."
		if isApprove {
			msg = "Pesanan Penjualan (SO) berhasil DISETUJUI dan siap diproses oleh Gudang."
		}

		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": msg,
			"data":    doc,
		})
		return
	}

	// Purchase
	var doc models.Purchase
	if err := ac.DB.First(&doc, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Dokumen Pesanan Pembelian (PO) tidak ditemukan.",
		})
		return
	}
	if doc.Status != "Menunggu Persetujuan" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":  "error",
			"message": "Dokumen tidak dalam status Menunggu Persetujuan.",
		})
		return
	}

	newNotes := strings.TrimSpace(fmt.Sprintf("%s\n%s Oleh: %s (%s)", doc.Notes, stampTag, approverName, nowStr))
	if err := ac.DB.Model(&doc).Updates(map[string]interface{}{
		"status": newStatus,
		"notes":  newNotes,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal memperbarui status Pesanan Pembelian (PO).",
		})
		return
	}

	msg := "Pesanan Pembelian (PO) telah DITOLAK secara permanen."
	if isApprove {
		msg = "Pesanan Pembelian (PO) berhasil DISETUJUI dan siap diproses oleh Gudang."
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": msg,
		"data":    doc,
	})
}