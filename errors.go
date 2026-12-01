package goutil

import "errors"

// Verification errors
var (
	ErrVerification      = errors.New("verification")
	ErrTidy              = errors.New("tidy failed")
	ErrVet               = errors.New("vet failed")
	ErrTest              = errors.New("test failed")
	ErrLint              = errors.New("lint failed")
	ErrGopls             = errors.New("gopls failed")
	ErrToolTimeout       = errors.New("tool timeout")
	ErrToolNotFound      = errors.New("tool not found")
	ErrToolExecution     = errors.New("tool execution failed")
	ErrCacheClean        = errors.New("cache clean")
	ErrToolchainMismatch = errors.New("toolchain mismatch")
)

// Module errors
var (
	ErrModuleNotFound      = errors.New("module not found")
	ErrInvalidModule       = errors.New("invalid module")
	ErrInvalidModulePath   = errors.New("invalid module path")
	ErrNestedModuleWalk    = errors.New("nested module walk failed")
	ErrImportScan          = errors.New("import scan failed")
	ErrModuleCycle         = errors.New("module requires form a cycle")
	ErrDuplicateModulePath = errors.New("duplicate module path")
)

// Replace directive errors
var (
	ErrReplaceClassification = errors.New("replace classification failed")
)
