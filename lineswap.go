package main

import (
	"cmms-api/token"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type LineSwap struct {
	Id               uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	IssueNo          string    `json:"issueno" gorm:"size:20"`
	Phone            Phone     `json:"phone" gorm:"foreignKey:PhoneId"`
	PhoneId          *uint64   `json:"phoneid"`
	Created          time.Time `json:"created"`
	LineType         int       `json:"linetype"`
	IssueType        int       `json:"issuetype"`
	IssueInquiry     int       `json:"issueinquiry"`
	IssueContactNo   string    `json:"issuecontactno"`
	IssueDescription string    `json:"issuedescription"`
	IssueRemark      string    `json:"issueremark"`
	FinishedDate     time.Time `json:"finisheddate"`
	Status           int       `json:"status"`
}

type Report struct {
	Type    int `json:"type" gorm:"column:type"`
	SubType int `json:"subtype" gorm:"column:subtype"`
	Total   int `json:"total" gorm:"column:total"`
}

type LineSwapHandler struct {
	DB *gorm.DB
}

func (h *LineSwapHandler) Initialize(dsn string) {
	var err error
	var db *gorm.DB

	if db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{}); err != nil {
		log.Panic(err)
	}

	db.AutoMigrate(&LineSwap{}, &FileAttach{})
	h.DB = db
}

func (h *LineSwapHandler) Save(c *gin.Context) {
	var t = c.Param("token")

	var claim, err = token.VerifyToken(t)
	if err != nil {
		log.Panic(err)
	}

	if claim.Role == 1 || claim.Role == 4 || claim.Role == 5 {
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			log.Panic(err)
		}

		var issue LineSwap
		json.Unmarshal(body, &issue)

		if issue.IssueNo == "" {
			var s LineSwap
			var count int64

			year, _, _ := time.Now().Date()
			h.DB.Where("year(created)=? and issue_no <> ''", year).Order("issue_no desc").Last(&s).Count(&count)

			if count == 0 {
				issue.IssueNo = fmt.Sprintf("%d-00001", year)

			} else {
				a, _ := strconv.Atoi(strings.Split(s.IssueNo, "-")[1])
				b := fmt.Sprintf("0000%d", a+1)
				issue.IssueNo = fmt.Sprintf("%d-%s", year, b[len(b)-5:])
			}
		}

		h.DB.Save(&issue)
		h.DB.Save(&issue.Phone)

		c.JSON(http.StatusOK, gin.H{"lineswap": issue.IssueNo, "success": true})
	}
}

func (h *LineSwapHandler) FindById(c *gin.Context) {
	var t = c.Param("token")

	var claim, err = token.VerifyToken(t)
	if err != nil {
		log.Panic(err)
	}

	if claim.Role == 1 || claim.Role == 4 || claim.Role == 5 {
		idParam := c.Param("id")

		var lineSwap LineSwap
		if err := h.DB.Preload("Phone").First(&lineSwap, idParam).Error; err != nil {
			c.JSON(404, gin.H{"error": "LineSwap not found"})
			return
		}

		c.JSON(200, lineSwap)
	}
}

func (h *LineSwapHandler) FindByDate(c *gin.Context) {
	frmDateParam := c.Param("frmdate")
	toDateParam := c.Param("todate")

	frmDate, err := time.Parse("2006-01-02", frmDateParam)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid from date"})
		return
	}

	toDate, err := time.Parse("2006-01-02", toDateParam)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid to date"})
		return
	}

	var lineSwaps []LineSwap
	if err := h.DB.Where("created BETWEEN ? AND ?", frmDate, toDate).Find(&lineSwaps).Error; err != nil {
		c.JSON(500, gin.H{"error": "Database error"})
		return
	}

	c.JSON(200, lineSwaps)
}

func (h *LineSwapHandler) FindToday(c *gin.Context) {
	var lineSwaps []LineSwap

	fmt.Println("Finding today's line swaps...")

	//if err := h.DB.Preload("Phone").Preload("Tech").Where("created BETWEEN ? AND ?", startOfDay, endOfDay).Find(&lineSwaps).Error; err != nil {
	if err := h.DB.Preload("Phone").Where("DATE(created) = CURDATE()").Find(&lineSwaps).Error; err != nil {
		c.JSON(500, gin.H{"error": "Database error"})
		return
	}

	c.JSON(200, lineSwaps)
}

func (h *LineSwapHandler) FindOnProcess(c *gin.Context) {
	var t = c.Param("token")

	var claim, err = token.VerifyToken(t)
	if err != nil {
		log.Panic(err)
	}

	if claim.Role == 1 || claim.Role == 4 || claim.Role == 5 {
		var issues []LineSwap

		h.DB.Model(&LineSwap{}).Preload("Phone").Where("status=0").Find(&issues)
		c.JSON(http.StatusOK, issues)
	}
}

func (h *LineSwapHandler) FindFinished(c *gin.Context) {
	var t = c.Param("token")

	var claim, err = token.VerifyToken(t)
	if err != nil {
		log.Panic(err)
	}

	if claim.Role == 1 || claim.Role == 4 || claim.Role == 5 {
		var issues []LineSwap

		h.DB.Model(&LineSwap{}).Preload("Phone").Where("status=0").Find(&issues)
		c.JSON(http.StatusOK, issues)
	}
}

func (h *LineSwapHandler) FindDaily(c *gin.Context) {
	var t = c.Param("token")

	var claim, err = token.VerifyToken(t)
	if err != nil {
		log.Panic(err)
	}

	if claim.Role == 1 || claim.Role == 4 || claim.Role == 5 {
		var dateParam = c.Param("date")

		var issues []LineSwap

		h.DB.Model(&LineSwap{}).Preload("Phone").Where("DATE(created) = ?", dateParam).Find(&issues)
		c.JSON(http.StatusOK, issues)
	}
}

func (h *LineSwapHandler) ReportDailyAll(c *gin.Context) {
	var t = c.Param("token")

	var claim, err = token.VerifyToken(t)
	if err != nil {
		log.Panic(err)
	}

	if claim.Role == 1 || claim.Role == 2 || claim.Role == 4 || claim.Role == 5 {
		var dateParam = c.Param("date")

		var reports []Report

		h.DB.Model(&LineSwap{}).
			Select("line_type as type, 0 as subtype, COUNT(*) as total").
			Where("DATE(created) = ? AND line_type IS NOT NULL", dateParam).
			Group("line_type").
			Find(&reports)
		c.JSON(http.StatusOK, reports)
	}
}

func (h *LineSwapHandler) ReportByPeriod(c *gin.Context) {
	var t = c.Param("token")

	var claim, err = token.VerifyToken(t)
	if err != nil {
		log.Panic(err)
	}

	if claim.Role == 1 || claim.Role == 4 || claim.Role == 5 {
		var frmdateParam = c.Param("frmdate")
		var todateParam = c.Param("todate")
		var rs []LineSwap

		fmt.Println("frmdate: ", frmdateParam, ", todata: ", todateParam)

		h.DB.Model(&LineSwap{}).
			Preload("Phone").
			Where("DATE(created) BETWEEN ? AND ?", frmdateParam, todateParam).
			Find(&rs)
		c.JSON(http.StatusOK, rs)
	}
}

func (h *LineSwapHandler) ReportDaily(c *gin.Context) {
	var t = c.Param("token")

	var claim, err = token.VerifyToken(t)
	if err != nil {
		log.Panic(err)
	}

	if claim.Role == 1 || claim.Role == 2 || claim.Role == 4 || claim.Role == 5 {
		var dateParam = c.Param("date")
		var typeParam = c.Param("type")
		var reports []Report

		h.DB.Raw(`
		SELECT issue_type as type, issue_inquiry as subtype, count(*) as total
		FROM line_swaps
		WHERE DATE(created) = ? AND line_type = ?
		GROUP BY issue_type, issue_inquiry`, dateParam, typeParam).Find(&reports)

		c.JSON(http.StatusOK, reports)
	}
}

func (h *LineSwapHandler) ReportPeriodAll(c *gin.Context) {
	var t = c.Param("token")

	var claim, err = token.VerifyToken(t)
	if err != nil {
		log.Panic(err)
	}

	if claim.Role == 1 || claim.Role == 4 || claim.Role == 5 {
		var frmdateParam = c.Param("frmdate")
		var toDateParam = c.Param("todate")
		var reports []Report

		h.DB.Raw(`
		SELECT line_type as type, 0 as subtype, count(*) as total
		FROM line_swaps
		WHERE DATE(created) BETWEEN ? AND ? 
		GROUP BY line_type`, frmdateParam, toDateParam).Find(&reports)

		c.JSON(http.StatusOK, reports)
	}
}

func (h *LineSwapHandler) ReportPeriod(c *gin.Context) {
	var t = c.Param("token")

	var claim, err = token.VerifyToken(t)
	if err != nil {
		log.Panic(err)
	}

	if claim.Role == 1 || claim.Role == 4 || claim.Role == 5 {
		var frmdateParam = c.Param("frmdate")
		var toDateParam = c.Param("todate")
		var typeParam = c.Param("type")
		var reports []Report

		h.DB.Raw(`
		SELECT issue_type as type, issue_inquiry as subtype, count(*) as total
		FROM line_swaps
		WHERE DATE(created) BETWEEN ? AND ? AND line_type = ?
		GROUP BY issue_type, issue_inquiry`, frmdateParam, toDateParam, typeParam).Find(&reports)
		c.JSON(http.StatusOK, reports)
	}
}
