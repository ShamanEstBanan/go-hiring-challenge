package categorieshttp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mytheresa/go-hiring-challenge/internal/adapter/db/postgres"
	"github.com/joho/godotenv"
	"github.com/mytheresa/go-hiring-challenge/internal/usecase/categories"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestCategoriesIntegration_CreateAndList(t *testing.T) {
	if os.Getenv("INTEGRATION_TESTS") != "1" {
		t.Skip("set INTEGRATION_TESTS=1 to run integration tests")
	}

	repoRoot := mustLoadEnv(t)
	db, closeDB := postgres.New(
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"),
		os.Getenv("POSTGRES_HOST"),
		os.Getenv("POSTGRES_PORT"),
	)
	t.Cleanup(func() { _ = closeDB() })

	sqlDir := os.Getenv("POSTGRES_SQL_DIR")
	if !filepath.IsAbs(sqlDir) {
		sqlDir = filepath.Join(repoRoot, sqlDir)
	}
	require.NoError(t, runSQLFiles(db, sqlDir, []string{
		"000-truncate.sql",
		"001-categories.sql",
	}))

	repo := postgres.NewCategoriesRepository(db)
	service := categories.NewService(repo)
	handler := NewHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /categories", handler.HandleList)
	mux.HandleFunc("POST /categories", handler.HandleCreate)

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	payload := `{"code":"INTEGRATION","name":"Integration Category"}`
	resp, err := server.Client().Post(server.URL+"/categories", "application/json", strings.NewReader(payload))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var created CategoryResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	require.Equal(t, "INTEGRATION", created.Code)
	require.Equal(t, "Integration Category", created.Name)

	listResp, err := server.Client().Get(server.URL + "/categories")
	require.NoError(t, err)
	defer listResp.Body.Close()
	require.Equal(t, http.StatusOK, listResp.StatusCode)

	var list ListResponse
	require.NoError(t, json.NewDecoder(listResp.Body).Decode(&list))
	require.Len(t, list.Categories, 1)
	require.Equal(t, "INTEGRATION", list.Categories[0].Code)
	require.Equal(t, "Integration Category", list.Categories[0].Name)

	var count int64
	require.NoError(t, db.WithContext(context.Background()).
		Table("categories").
		Where("code = ?", "INTEGRATION").
		Count(&count).Error)
	require.Equal(t, int64(1), count)
}

func runSQLFiles(db *gorm.DB, dir string, filenames []string) error {
	for _, filename := range filenames {
		path := filepath.Join(dir, filename)
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := db.Exec(string(content)).Error; err != nil {
			return err
		}
	}
	return nil
}

func mustLoadEnv(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	require.NoError(t, err)

	dir := wd
	for {
		envPath := filepath.Join(dir, ".env")
		if _, err := os.Stat(envPath); err == nil {
			require.NoError(t, godotenv.Load(envPath))
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	t.Fatalf(".env not found from %s", wd)
	return ""
}
