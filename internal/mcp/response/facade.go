// Package response is the stable facade over the response sub-packages.
//
// The implementation used to live in one package; it now lives in focused
// sub-packages so no single package accumulates every response concern:
//
//   - response/shape     — result-shape derivation, bounded samples, projection
//   - response/recommend — jq recipes generated from a derived shape
//   - response/serialize — output-mode selection, file_ref envelopes, temp
//     files, TSV/JSON serialization
//   - response/evidence  — issue/task-ready evidence bundles
//
// This package re-exports the previous public surface so callers keep one
// import path while the code behind it stays split. It carries no logic of
// its own: every exported identifier below is an alias for its sub-package
// counterpart.
package response

import (
	"github.com/yaleh/meta-cc/internal/mcp/response/evidence"
	"github.com/yaleh/meta-cc/internal/mcp/response/recommend"
	"github.com/yaleh/meta-cc/internal/mcp/response/serialize"
	"github.com/yaleh/meta-cc/internal/mcp/response/shape"
)

// Shape contract.
const (
	ShapeSchemaVersion = shape.ShapeSchemaVersion

	ShapeTypeObject  = shape.ShapeTypeObject
	ShapeTypeArray   = shape.ShapeTypeArray
	ShapeTypeString  = shape.ShapeTypeString
	ShapeTypeNumber  = shape.ShapeTypeNumber
	ShapeTypeBoolean = shape.ShapeTypeBoolean
	ShapeTypeNull    = shape.ShapeTypeNull
	ShapeTypeMixed   = shape.ShapeTypeMixed
)

// Output-mode contract.
const (
	DefaultInlineThresholdBytes = serialize.DefaultInlineThresholdBytes

	OutputModeAuto    = serialize.OutputModeAuto
	OutputModeInline  = serialize.OutputModeInline
	OutputModeFileRef = serialize.OutputModeFileRef
)

// Evidence contract.
const EvidenceBundleVersion = evidence.EvidenceBundleVersion

// Types.
type (
	ResultShape      = shape.ResultShape
	ShapeNode        = shape.ShapeNode
	Recipe           = recommend.Recipe
	FileReference    = serialize.FileReference
	OutputModeConfig = serialize.OutputModeConfig
	TempFileManager  = serialize.TempFileManager
)

// Result shaping.
var (
	DeriveResultShape  = shape.DeriveResultShape
	BuildBoundedSample = shape.BuildBoundedSample
	ProjectRecords     = shape.ProjectRecords
)

// Recipe recommendation.
var (
	GenerateRecipes = recommend.GenerateRecipes
	ValidateRecipes = recommend.ValidateRecipes
)

// Output mode and serialization.
var (
	IsValidOutputMode          = serialize.IsValidOutputMode
	DefaultOutputModeConfig    = serialize.DefaultOutputModeConfig
	CalculateOutputSize        = serialize.CalculateOutputSize
	SelectOutputMode           = serialize.SelectOutputMode
	SelectOutputModeWithConfig = serialize.SelectOutputModeWithConfig
	GetOutputModeConfig        = serialize.GetOutputModeConfig
	SerializeResponse          = serialize.SerializeResponse
	SerializeResponseTSV       = serialize.SerializeResponseTSV
	RecordsToTSV               = serialize.RecordsToTSV
)

// Temp-file and session-cache management.
var (
	GetSessionCacheDir    = serialize.GetSessionCacheDir
	CleanupSessionCache   = serialize.CleanupSessionCache
	CreateTempFilePath    = serialize.CreateTempFilePath
	WriteJSONLFile        = serialize.WriteJSONLFile
	CleanupOldFiles       = serialize.CleanupOldFiles
	ExecuteCleanupTool    = serialize.ExecuteCleanupTool
	GenerateFileReference = serialize.GenerateFileReference
	ExtractFields         = serialize.ExtractFields
	GenerateSummary       = serialize.GenerateSummary
)

// Envelope adaptation.
var (
	AdaptResponse        = serialize.AdaptResponse
	BuildInlineResponse  = serialize.BuildInlineResponse
	BuildFileRefResponse = serialize.BuildFileRefResponse
	GetSessionHash       = serialize.GetSessionHash
)

// Evidence bundles.
var BuildEvidenceBundle = evidence.BuildEvidenceBundle
