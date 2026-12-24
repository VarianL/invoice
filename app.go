package main

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"invoice-exporter-desk/exporter"
	"invoice-exporter-desk/parser"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// 1. SelectFiles 打开原生文件选择框（支持多选）
func (a *App) SelectFiles() ([]string, error) {
	// TODO 支持pdf
	return runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择发票文件 (XML 或 ZIP 压缩包)",
		Filters: []runtime.FileFilter{
			{DisplayName: "发票与压缩包 (*.xml;*.zip)", Pattern: "*.xml;*.zip"},
		},
	})
}

// 2. ParseFiles 批量解析文件路径，返回明细数组供前端表格预览
func (a *App) ParseFiles(paths  []string) ([]parser.InvoiceItem, error) {
	var allItems []parser.InvoiceItem

	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("无法访问路径 [%s]: %w", p, err)
		}

		if info.IsDir() {
			// 1. 如果是文件夹，递归遍历里面的所有文件
			err := filepath.WalkDir(p, func(subPath string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				items, err := parseSingleLocalFile(subPath)
				if err != nil {
					return err
				}
				allItems = append(allItems, items...)
				return nil
			})
			if err != nil {
				return nil, err
			}
		} else {
			// 2. 如果是单个文件（.xml 或 .zip）
			items, err := parseSingleLocalFile(p)
			if err != nil {
				return nil, err
			}
			allItems = append(allItems, items...)
		}
	}

	return allItems, nil
}

func parseSingleLocalFile(filePath string) ([]parser.InvoiceItem, error) {
	lower := strings.ToLower(filePath)
	if strings.HasSuffix(lower, ".xml") {
		return parser.ParseXML(filePath)
	}
	if strings.HasSuffix(lower, ".zip") {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("读取压缩包 [%s] 失败: %w", filepath.Base(filePath), err)
		}
		return parseZipBytes(data, filepath.Base(filePath))
	}
	return nil, nil // 忽略压缩包或文件夹中的其他无关文件（如说明文档、图片等）
}

func parseZipBytes(zipData []byte, zipName string) ([]parser.InvoiceItem, error) {
	reader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, fmt.Errorf("解压 [%s] 失败（可能已损坏或非标准 ZIP）: %w", zipName, err)
	}

	var items []parser.InvoiceItem
	for _, f := range reader.File {
		if f.FileInfo().IsDir() {
			continue
		}

		lowerName := strings.ToLower(f.Name)
		// 跳过 macOS 压缩包自带的隐藏元数据目录
		if strings.Contains(lowerName, "__macosx/") {
			continue
		}

		// 处理 ZIP 内的 XML 文件
		if strings.HasSuffix(lowerName, ".xml") {
			rc, err := f.Open()
			if err != nil {
				return nil, fmt.Errorf("读取压缩包内文件 [%s] 失败: %w", f.Name, err)
			}
			xmlBytes, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return nil, fmt.Errorf("读取 [%s] 内容失败: %w", f.Name, err)
			}

			parsed, err := parser.ParseXMLBytes(xmlBytes)
			if err != nil {
				return nil, fmt.Errorf("解析 [%s -> %s] 失败: %w", zipName, f.Name, err)
			}
			items = append(items, parsed...)
		} else if strings.HasSuffix(lowerName, ".pdf") {
			//todo pdf支持
		}

		// 如果 ZIP 里面还套着一层子 ZIP，继续递归解压
		if strings.HasSuffix(lowerName, ".zip") {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			subZipBytes, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return nil, err
			}

			subItems, err := parseZipBytes(subZipBytes, f.Name)
			if err != nil {
				return nil, err
			}
			items = append(items, subItems...)
		}
	}
	return items, nil
}

// 3. ExportExcel 接收前端当前预览的数据并导出为 Excel
func (a *App) ExportExcel(items []parser.InvoiceItem) (string, error) {
	if len(items) == 0 {
		return "", fmt.Errorf("没有可导出的数据")
	}

	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "保存 Excel 文件",
		DefaultFilename: "发票明细汇总.xlsx",
		Filters: []runtime.FileFilter{
			{DisplayName: "Excel 表格 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
	if err != nil || savePath == "" {
		return "", err
	}

	if err := exporter.ExportToExcel(items, savePath); err != nil {
		return "", err
	}
	return savePath, nil
}

func (a *App) ProcessFiles(filePaths []string) (string, error) {
	var allItems []parser.InvoiceItem

	for _, path := range filePaths {
		var items []parser.InvoiceItem
		var err error

		if strings.HasSuffix(strings.ToLower(path), ".xml") {
			items, err = parser.ParseXML(path)
		} else if strings.HasSuffix(strings.ToLower(path), ".pdf") {
			items, err = parser.ParsePDF(path)
		}
		if err != nil {
			return "", fmt.Errorf("解析文件 %s 失败: %w", path, err)
		}
		allItems = append(allItems, items...)
	}

	// 弹出原生保存对话框
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: "发票明细汇总.xlsx",
		Filters:         []runtime.FileFilter{{DisplayName: "Excel 文件", Pattern: "*.xlsx"}},
	})
	if err != nil || savePath == "" {
		return "", err
	}

	return savePath, exporter.ExportToExcel(allItems, savePath)
}
