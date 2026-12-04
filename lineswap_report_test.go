package main

import (
	"cmms-api/token"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type reportTestDriver struct{}
type reportTestConn struct{}
type reportTestRows struct{ done bool }

func (reportTestDriver) Open(string) (driver.Conn, error) { return reportTestConn{}, nil }
func (reportTestConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected prepare")
}
func (reportTestConn) Close() error              { return nil }
func (reportTestConn) Begin() (driver.Tx, error) { return nil, errors.New("unexpected transaction") }
func (reportTestConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return &reportTestRows{}, nil
}
func (*reportTestRows) Columns() []string { return []string{"type", "subtype", "total"} }
func (*reportTestRows) Close() error      { return nil }
func (r *reportTestRows) Next(values []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	values[0], values[1], values[2] = int64(1), int64(1), int64(5)
	return nil
}

func TestDailyReportsAllowTechnicians(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret-with-at-least-32-bytes-long")

	sql.Register("daily-report-test", reportTestDriver{})
	db, err := sql.Open("daily-report-test", "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	gormDB, err := gorm.Open(mysql.New(mysql.Config{Conn: db, SkipInitializeWithVersion: true}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	handler := &LineSwapHandler{DB: gormDB}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/all/:token/:date", handler.ReportDailyAll)
	router.GET("/detail/:token/:date/:type", handler.ReportDaily)

	accessToken, err := token.GenerateToken("test", "", 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"/all/" + accessToken + "/2026-12-04",
		"/detail/" + accessToken + "/2026-12-04/1",
	} {
		t.Run(path[:7], func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			var reports []Report
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", response.Code)
			}
			if err := json.Unmarshal(response.Body.Bytes(), &reports); err != nil {
				t.Fatalf("invalid report response: %v", err)
			}
			if len(reports) != 1 || reports[0].Total != 5 {
				t.Fatalf("unexpected report: %+v", reports)
			}
		})
	}
}
