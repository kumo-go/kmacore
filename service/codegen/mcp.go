package codegen

import (
	"context"
	"os"
	"path/filepath"
	"text/template"

	"github.com/kumo-go/kmacore/global"
	"github.com/kumo-go/kmacore/model/codegen"
	"github.com/kumo-go/kmacore/model/common"
	"github.com/kumo-go/kmacore/utils/autocode"
)

func (s *autoCodeTemplate) CreateMcp(ctx context.Context, info codegen.AutoMcpTool) (toolFilePath string, err error) {
	mcpTemplatePath := filepath.Join(global.KMA_CONFIG.AutoCode.Root, global.KMA_CONFIG.AutoCode.Server, "resource", "mcp", "tools.tpl")
	mcpToolPath := filepath.Join(global.KMA_CONFIG.AutoCode.Root, global.KMA_CONFIG.AutoCode.Server, "mcp")

	var files *template.Template

	templateName := filepath.Base(mcpTemplatePath)

	files, err = template.New(templateName).Funcs(autocode.GetTemplateFuncMap()).ParseFiles(mcpTemplatePath)
	if err != nil {
		return
	}

	fileName := common.HumpToUnderscore(info.Name)

	toolFilePath = filepath.Join(mcpToolPath, fileName+".go")

	f, err := os.Create(toolFilePath)
	if err != nil {
		return
	}
	defer f.Close()

	// 执行模板，将内容写入文件
	err = files.Execute(f, info)
	if err != nil {
		return
	}

	return

}
