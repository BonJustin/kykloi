package graph

import (
	"fmt"
)

// BoundaryViolation describes a cross-context security violation where a public
// document embeds secure media, or a secure document embeds public media.
type BoundaryViolation struct {
	SourceRelPath   string `json:"source_rel_path"`
	TargetRelPath   string `json:"target_rel_path"`
	TargetCanonical string `json:"target_canonical,omitempty"`
	RawTarget       string `json:"raw_target,omitempty"`
	LineNumber      int    `json:"line_number"`
	SourceIsSecure  bool   `json:"source_is_secure"`
	TargetIsSecure  bool   `json:"target_is_secure"`
	Message         string `json:"message"`
}

// TargetInfo encapsulates the security and media classification of a target file.
type TargetInfo struct {
	RelPath  string `json:"rel_path"`
	IsMedia  bool   `json:"is_media"`
	IsSecure bool   `json:"is_secure"`
}

// TargetResolver defines an interface to look up a target file by canonical filename, stem, or path.
type TargetResolver interface {
	ResolveTarget(key string) (TargetInfo, bool)
}

// MapTargetResolver implements TargetResolver using an in-memory map.
type MapTargetResolver map[string]TargetInfo

// ResolveTarget looks up a key (canonical filename, stem, or rel_path) in the map.
func (m MapTargetResolver) ResolveTarget(key string) (TargetInfo, bool) {
	info, ok := m[key]
	return info, ok
}

// FileSecurityProfile encapsulates file identity and security context for building resolvers.
type FileSecurityProfile struct {
	RelPath           string `json:"rel_path"`
	CanonicalFilename string `json:"canonical_filename"`
	Stem              string `json:"stem"`
	IsMedia           bool   `json:"is_media"`
	IsSecure          bool   `json:"is_secure"`
}

// BuildTargetResolver constructs a MapTargetResolver indexed by canonical filename, stem, and rel_path.
func BuildTargetResolver(profiles []FileSecurityProfile) MapTargetResolver {
	resolver := make(MapTargetResolver, len(profiles)*3)
	for _, p := range profiles {
		target := TargetInfo{
			RelPath:  p.RelPath,
			IsMedia:  p.IsMedia,
			IsSecure: p.IsSecure,
		}
		if p.CanonicalFilename != "" {
			resolver[p.CanonicalFilename] = target
		}
		if p.Stem != "" {
			resolver[p.Stem] = target
		}
		if p.RelPath != "" {
			resolver[p.RelPath] = target
		}
	}
	return resolver
}

// AuditDocumentBoundaries inspects the extracted links of a single document
// and returns all cross-context media security boundary violations.
func AuditDocumentBoundaries(
	sourceRelPath string,
	sourceIsSecure bool,
	links []ExtractedLink,
	resolver TargetResolver,
) []BoundaryViolation {
	if len(links) == 0 || resolver == nil {
		return nil
	}

	var violations []BoundaryViolation

	for _, link := range links {
		// Attempt resolution by canonical filename, then by stem, then by raw target path
		target, found := resolver.ResolveTarget(link.TargetCanonical)
		if !found && link.TargetStem != "" {
			target, found = resolver.ResolveTarget(link.TargetStem)
		}
		if !found && link.TargetPath != "" {
			target, found = resolver.ResolveTarget(link.TargetPath)
		}

		if !found {
			continue
		}

		// Security violation occurs when media is embedded across security boundaries
		isMediaRef := link.IsImage || target.IsMedia
		if isMediaRef && sourceIsSecure != target.IsSecure {
			srcCtx := "PUBLIC"
			if sourceIsSecure {
				srcCtx = "SECURE"
			}
			dstCtx := "PUBLIC"
			if target.IsSecure {
				dstCtx = "SECURE"
			}

			msg := fmt.Sprintf("%s document embeds %s media asset %q", srcCtx, dstCtx, target.RelPath)
			violations = append(violations, BoundaryViolation{
				SourceRelPath:   sourceRelPath,
				TargetRelPath:   target.RelPath,
				TargetCanonical: link.TargetCanonical,
				RawTarget:       link.RawTarget,
				LineNumber:      link.LineNumber,
				SourceIsSecure:  sourceIsSecure,
				TargetIsSecure:  target.IsSecure,
				Message:         msg,
			})
		}
	}

	return violations
}
