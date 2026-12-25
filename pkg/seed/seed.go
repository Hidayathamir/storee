package seed

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/dto"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"gorm.io/gorm"
)

// ProductReindexer rebuilds the product search index from the database.
// The reason seed takes this narrow port is because pkg/seed must not import
// usecase or dependency_injection layers; cmd/seed adapts the usecase to it.
type ProductReindexer interface {
	Reindex(ctx context.Context) (dto.ReindexProductsResponse, error)
}

// Seed applies every *.sql seed file in filename order, then reindexes
// products so search works on a fresh database without a manual step.
// The reason reindex runs after all files is because reviews from a later
// seed file must be visible in the indexed documents.
func Seed(cfg *config.Config, db *gorm.DB, reindexer ProductReindexer) {
	dir := cfg.GetDatabaseSeeds()

	entries, err := os.ReadDir(dir)
	errkit.PanicIfErr(err)

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)

	for _, name := range files {
		content, err := os.ReadFile(filepath.Join(dir, name))
		errkit.PanicIfErr(err)

		up := upStatement(string(content))
		if strings.TrimSpace(up) == "" {
			continue
		}

		err = db.Exec(up).Error
		errkit.PanicIfErr(err)

		logkit.Logger.Infof("Applied seed %s", name)
	}

	reindexProducts(reindexer)
}

// reindexProducts is best-effort: seed data stays valid when Elasticsearch is
// down, and the operator can retry with POST /api/products/_reindex.
func reindexProducts(reindexer ProductReindexer) {
	if reindexer == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	res, err := reindexer.Reindex(ctx)
	if err != nil {
		logkit.Logger.WithError(err).Warn("product reindex after seed failed; run POST /api/products/_reindex to retry")
		return
	}

	logkit.Logger.Infof("Indexed %d products after seed", res.Indexed)
}

func upStatement(content string) string {
	const marker = "-- +migrate Up"
	idx := strings.Index(content, marker)
	if idx < 0 {
		return content
	}
	rest := content[idx+len(marker):]
	if down := strings.Index(rest, "-- +migrate Down"); down >= 0 {
		rest = rest[:down]
	}
	return rest
}
