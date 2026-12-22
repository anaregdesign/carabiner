package integration

import (
	"context"
	"net"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// Exercise the same product parsers, registration costs and admission path as
// the running combined fixture. Two readers alone reserve 16 MiB. At exactly
// that limit there is no room left for even one ordinary task.
func rejectUnderbudget(t *testing.T) {
	const addr = "127.0.0.1:18020"
	for _, tc := range []struct{ setting, value string }{{"CARABINER_POOL_RECEIVERS", "1"}, {"CARABINER_POOL_BYTES", "16777216"}} {
		t.Run(tc.setting, func(t *testing.T) {
			m := settings()
			mixed(m, "all")
			listenerSettings(m, addr)
			m[tc.setting] = tc.value
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, "/tools/carabiner")
			for k, v := range m {
				cmd.Env = append(cmd.Env, k+"="+v)
			}
			out, err := cmd.CombinedOutput()
			log := string(out)
			if err == nil || ctx.Err() != nil || !strings.Contains(log, "phase=register") ||
				!strings.Contains(log, "register searchlight:") || strings.Contains(log, "phase=bind") ||
				strings.Count(log, "phase=close") != strings.Count(log, "phase=open") {
				t.Fatalf("registration must reject the pool before serving and close each product, err=%v log=%s", err, log)
			}
			ln, err := net.Listen("tcp", addr)
			check(t, err)
			check(t, ln.Close())
		})
	}
}
