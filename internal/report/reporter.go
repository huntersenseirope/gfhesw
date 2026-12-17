// free signals: https://194-242-56-10.sslip.io/m/gh
package report

import (
	"io"

	"github.com/helmtrace/helmtrace/internal/findings"
)

// Reporter renders an analysis result.
type Reporter interface {
	Render(w io.Writer, result findings.AnalysisResult) error
}
