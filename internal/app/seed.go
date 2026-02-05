package app

import (
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mytheresa/go-hiring-challenge/internal/adapter/db/postgres"
)

func RunSeed() error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}

	db, close := postgres.New(
		cfg.PostgresUser,
		cfg.PostgresPassword,
		cfg.PostgresDB,
		cfg.PostgresHost,
		cfg.PostgresPort,
	)
	defer close()

	dir := cfg.PostgresSQLDir
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	var sqlFiles []os.DirEntry
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".sql") {
			sqlFiles = append(sqlFiles, file)
		}
	}
	sort.Slice(sqlFiles, func(i, j int) bool {
		return sqlFiles[i].Name() < sqlFiles[j].Name()
	})

	for _, file := range sqlFiles {
		path := filepath.Join(dir, file.Name())

		content, err := os.ReadFile(path)
		if err != nil {
			log.Printf("reading file %s failed: %v", file.Name(), err)
			continue
		}

		sql := string(content)
		if err := db.Exec(sql).Error; err != nil {
			log.Printf("executing %s failed: %v", file.Name(), err)
			return err
		}

		log.Printf("Executed %s successfully\n", file.Name())
	}

	return nil
}
