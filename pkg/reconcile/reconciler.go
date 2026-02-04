package reconcile

import (
	"io"
)

type Normalizer interface {
	Normalize(r io.Reader, ignoreCase bool) ([]string, error)
}

type Reconciler struct {
	Normalizers map[string]Normalizer
}

func NewReconciler() *Reconciler {
	return &Reconciler{
		Normalizers: make(map[string]Normalizer),
	}
}

func (r *Reconciler) RegisterNormalizer(format string, n Normalizer) {
	r.Normalizers[format] = n
}

type DiffResult struct {
	IsIdentical bool
	Lines       []DiffLine
}

type DiffLine struct {
	Type    DiffLineType
	Content string
	Index   int
}

type DiffLineType int

const (
	LineMatch DiffLineType = iota
	LineMismatch
	LineMissing
	LineExtra
)
