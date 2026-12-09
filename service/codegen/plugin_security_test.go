package codegen

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/kumo-go/kmacore/global"
	"github.com/kumo-go/kmacore/model/authorization"
	"github.com/kumo-go/kmacore/model/codegen"
	"github.com/kumo-go/kmacore/utils/testutil"
)

func configurePluginSecurityTest(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	old := global.KMA_CONFIG.AutoCode
	global.KMA_CONFIG.AutoCode.Root = root
	global.KMA_CONFIG.AutoCode.Server = "server"
	global.KMA_CONFIG.AutoCode.Web = "web"
	t.Cleanup(func() { global.KMA_CONFIG.AutoCode = old })
	return root
}

func TestRemoveRejectsTraversalBeforeDeleting(t *testing.T) {
	root := configurePluginSecurityTest(t)
	sentinel := filepath.Join(root, "sentinel")
	if err := os.MkdirAll(sentinel, 0755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(sentinel, "marker.txt")
	if err := os.WriteFile(marker, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}

	err := AutoCodePlugin.Remove(context.Background(), filepath.Join("..", "..", "sentinel"), "web")
	if err == nil {
		t.Fatal("Remove() error = nil, want invalid plugin name error")
	}
	if _, statErr := os.Stat(marker); statErr != nil {
		t.Fatalf("Remove() touched sentinel outside plugin root: %v", statErr)
	}
}

func TestRemoveRejectsUnknownPluginType(t *testing.T) {
	configurePluginSecurityTest(t)
	if err := AutoCodePlugin.Remove(context.Background(), "announcement", "desktop"); err == nil {
		t.Fatal("Remove() error = nil, want invalid plugin type error")
	}
}

func TestInitMenuReturnsParserError(t *testing.T) {
	root := configurePluginSecurityTest(t)
	testutil.NewMemoryDB(t, &authorization.SysBaseMenu{}, &authorization.SysBaseMenuParameter{}, &authorization.SysBaseMenuBtn{})
	path := filepath.Join(root, "server", "plugin", "announcement", "initialize", "menu.go")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("package initialize\nfunc ("), 0600); err != nil {
		t.Fatal(err)
	}

	if err := AutoCodePlugin.InitMenu(context.Background(), codegen.InitMenu{PlugName: "announcement"}); err == nil {
		t.Fatal("InitMenu() error = nil, want parser error")
	}
}

func TestInitAPIReturnsMissingArrayError(t *testing.T) {
	root := configurePluginSecurityTest(t)
	testutil.NewMemoryDB(t, &authorization.SysApi{})
	path := filepath.Join(root, "server", "plugin", "announcement", "initialize", "api.go")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("package initialize\nvar entities = []int{}\n"), 0600); err != nil {
		t.Fatal(err)
	}

	if err := AutoCodePlugin.InitAPI(context.Background(), codegen.InitApi{PlugName: "announcement"}); err == nil {
		t.Fatal("InitAPI() error = nil, want missing SysApi array error")
	}
}
