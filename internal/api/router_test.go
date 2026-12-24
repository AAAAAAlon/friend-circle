package api // 和 router.go 同包：可以直接调 NewRouter（

import (
	"encoding/json"     // JSON 编解码：把响应体解析回结构体
	"net/http"          // HTTP 状态码常量（StatusOK 等）
	"net/http/httptest" // 测试专用：内存版 HTTP 服务器，不占真实端口
	"path/filepath"     // 拼路径
	"testing"           // 测试框架

	"github.com/AAAAAAlon/friend-circle/internal/store" // 真开一个临时数据库
	"github.com/gin-gonic/gin"
)

// setupRouter 测试辅助：开一个临时 SQLite + 装配路由，返回可测试的路由
// 相当于测试的"环境准备"，每个用例都要，抽出来复用
func setupRouter(t *testing.T) *gin.Engine {
	t.Helper() // 告诉测试框架：我是辅助函数，报错时定位到调用处而不是这行

	// t.TempDir() 创建随测试自动删除的临时目录（等价 test 专用的 /tmp）
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := store.Open(dbPath) // 真开数据库（建表 PRAGMA 都会跑）
	if err != nil {
		t.Fatalf("open test database failed: %v", err)
	}
	t.Cleanup(func() {
		sqlDB, _ := db.DB()
		sqlDB.Close() // 测试结束后关连接（TempDir 的文件框架会删）
	})
	h := NewHandler(db, "")
	return NewRouter(h) // 装配好的路由（和 main.go 里一模一样的代码路径）
}

// TestHealthz 打 /healthz，期望 200 + {"status":"ok"}
func TestHealthz(t *testing.T) {
	router := setupRouter(t)

	// httptest.NewRecorder：一个"假响应记录器"，接住处理函数写的响应
	w := httptest.NewRecorder()
	// httptest.NewRequest：造一个假请求（GET /healthz）
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	router.ServeHTTP(w, req) // 让路由处理这个假请求，响应写进 w（全程内存，不监听端口）

	// 断言 1：状态码
	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	// 断言 2：响应体解析成 map 检查 status 字段
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status ok, got %q", body["status"])
	}
}

// TestListArticlesEmpty 打 /v1/articles，期望 200 + articles 是空数组（不是 null！）
func TestListArticlesEmpty(t *testing.T) {
	router := setupRouter(t)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/articles", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	// 用真结构体解析响应，验证 JSON 形状和 types.go 里定义的一致
	var resp ArticleListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if resp.Articles == nil {
		t.Fatal("articles must be empty array, not null") // make([]Article, 0) 的防回归断言
	}
	if len(resp.Articles) != 0 {
		t.Fatalf("expected 0 articles, got %d", len(resp.Articles))
	}
	if resp.NextCursor != "" {
		t.Fatalf("expected empty next_cursor, got %q", resp.NextCursor)
	}
}

// TestUnknownRoute 打不存在的路径，期望 404（验证路由表没有意外吞掉所有路径）
func TestUnknownRoute(t *testing.T) {
	router := setupRouter(t)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/no-such-route", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}
