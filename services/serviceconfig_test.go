package services

import (
	"os"
	"testing"
)

func TestDefaultAdminConfiguration(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("IS_DEBUG", "")
	t.Setenv("CSRF_SECRET", "")
	cfg := NewServiceConfig()
	if cfg.IsDebug || len(cfg.CSRFSecret) != 32 {
		t.Fatal("unexpected admin defaults")
	}
	f, err := os.Stat(".env")
	if err != nil {
		t.Fatal(err)
	}
	if f.Mode().Perm()&0077 != 0 {
		t.Fatal("new configuration must be private")
	}
	t.Setenv("IS_DEBUG", "true")
	if !NewServiceConfig().IsDebug {
		t.Fatal("explicit development setting ignored")
	}
}
