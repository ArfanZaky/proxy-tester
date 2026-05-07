package engine

import (
	"context"
	"fmt"
)

// CamoufoxEngine is a stub for future camoufox support.
type CamoufoxEngine struct{}

func NewCamoufox() *CamoufoxEngine { return &CamoufoxEngine{} }

func (c *CamoufoxEngine) Name() string { return "camoufox" }

func (c *CamoufoxEngine) Test(ctx context.Context, proxyInfo ProxyInfo, logFn LogFunc) (*Result, error) {
	logFn("warn", "Camoufox engine is not yet implemented")
	return &Result{
		Engine: "camoufox",
		Error:  fmt.Sprintf("camoufox engine not yet implemented — use rod instead"),
	}, nil
}
