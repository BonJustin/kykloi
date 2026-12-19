// Package pipeline provides publishing pipeline interfaces and implementations
// for static website compilation (HTML SSG), Pandoc management, and preview serving.
package pipeline

import (
	"context"
	"time"

	"github.com/BonJustin/wyrdgewin/internal/ledger"
	"github.com/BonJustin/wyrdgewin/internal/vault"
)

// Pipeline defines the standard contract for output publishing engines (e.g. HTML, PDF, EPUB).
type Pipeline interface {
	// Name returns the unique slug identifier for the pipeline (e.g. "html").
	Name() string

	// Description returns a human-readable summary of the pipeline.
	Description() string

	// Build executes the compilation pipeline against the vault.
	Build(ctx context.Context, v *vault.Vault, db *ledger.DB, opts BuildOptions) (*BuildResult, error)

	// Clean purges generated build artifacts from the vault's dist directory.
	Clean(v *vault.Vault) error
}

// BuildOptions configures a pipeline build execution.
type BuildOptions struct {
	DryRun     bool
	Clean      bool
	Workers    int
	Passphrase string
	Verbose    bool
}

// BuildResult captures compilation metrics and outcomes.
type BuildResult struct {
	PipelineName   string        `json:"pipeline_name"`
	Success        bool          `json:"success"`
	ArtifactsBuilt int           `json:"artifacts_built"`
	TotalArtifacts int           `json:"total_artifacts"`
	OrphansPruned  int           `json:"orphans_pruned"`
	Duration       time.Duration `json:"duration"`
	Error          string        `json:"error,omitempty"`
}
