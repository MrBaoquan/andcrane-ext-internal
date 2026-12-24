package main

import (
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	assetEntryLimit = 50000
	assetDepthLimit = 32
	assetPathBytes  = 384
)

type assetGroup struct {
	Count     int      `json:"count"`
	Samples   []string `json:"samples,omitempty"`
	Truncated bool     `json:"truncated,omitempty"`
}

type assetInventory struct {
	UIPrefabs     assetGroup `json:"ui_prefabs"`
	Videos        assetGroup `json:"videos"`
	OtherPrefabs  assetGroup `json:"other_prefabs"`
	Audio         assetGroup `json:"audio"`
	Animations    assetGroup `json:"animations"`
	Images        assetGroup `json:"images"`
	ScanTruncated bool       `json:"scan_truncated"`
	ReadErrors    int        `json:"read_errors"`
	SkippedLinks  int        `json:"skipped_links,omitempty"`
	Hint          string     `json:"hint,omitempty"`
}

func (g *assetGroup) add(path string, limit int) {
	g.Count++
	if len(g.Samples) >= limit || len(path) > assetPathBytes {
		g.Truncated = true
		return
	}
	g.Samples = append(g.Samples, path)
}

func (inv *assetInventory) record(path string, ui bool) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".prefab":
		if ui {
			inv.UIPrefabs.add(path, 8)
		} else {
			inv.OtherPrefabs.add(path, 3)
		}
	case ".mp4", ".mov", ".webm", ".m4v", ".avi", ".mpg", ".mpeg", ".wmv", ".mkv", ".ogv":
		inv.Videos.add(path, 8)
	case ".wav", ".mp3", ".ogg", ".aif", ".aiff", ".m4a", ".flac":
		inv.Audio.add(path, 3)
	case ".anim", ".controller", ".overridecontroller", ".playable":
		inv.Animations.add(path, 3)
	case ".png", ".jpg", ".jpeg", ".webp", ".tga", ".psd", ".gif", ".bmp", ".tif", ".tiff":
		inv.Images.add(path, 2)
	}
}

// Windows 目录联接在 Go 中可标为 ModeIrregular，不能只排除 ModeSymlink。
const assetLinkModes = os.ModeSymlink | os.ModeIrregular

// 先看常见页面和媒体目录，避免控件或贴图库先耗尽样例和扫描预算。
func priorityAssetDir(entry os.DirEntry) bool {
	if entry.IsDir() {
		switch strings.ToLower(entry.Name()) {
		case "resources", "ui prefabs", "uiprefabs", "windows", "pages", "streamingassets", "videos", "video":
			return true
		}
	}
	return false
}

func inspectAssets(dir string, budget int) assetInventory {
	var inv assetInventory
	info, err := os.Lstat(dir)
	switch {
	case err != nil:
		inv.ReadErrors++
	case info.Mode()&assetLinkModes != 0:
		inv.SkippedLinks++
	case !info.IsDir():
		inv.ReadErrors++
	default:
		inv.scan(dir, "Assets", false, 0, &budget)
	}
	switch {
	case inv.ScanTruncated || inv.ReadErrors != 0 || inv.SkippedLinks != 0:
		inv.Hint = "盘点不完整，先补查工程，按需求映射并复用已有页面、节点和媒体。"
	case inv.UIPrefabs.Count+inv.OtherPrefabs.Count+inv.Videos.Count+inv.Audio.Count+inv.Animations.Count+inv.Images.Count > 0:
		inv.Hint = "先按需求映射并复用已有页面、节点和媒体，核对加载方式和运行实例。"
	}
	return inv
}

func (inv *assetInventory) scan(dir, rel string, ui bool, depth int, remaining *int) {
	if depth > assetDepthLimit || *remaining <= 0 {
		inv.ScanTruncated = true
		return
	}
	f, err := os.Open(dir)
	if err != nil {
		inv.ReadErrors++
		return
	}
	// 不用 os.ReadDir 一次读入任意大目录。超预算时舍弃无序前缀，避免样例取决于文件系统枚举顺序。
	entries, err := f.ReadDir(*remaining + 1)
	f.Close()
	*remaining -= len(entries)
	if err != nil && err != io.EOF {
		inv.ReadErrors++
		return
	}
	if *remaining < 0 {
		inv.ScanTruncated = true
		return
	}
	sort.Slice(entries, func(i, j int) bool {
		if a, b := priorityAssetDir(entries[i]), priorityAssetDir(entries[j]); a != b {
			return a
		}
		return entries[i].Name() < entries[j].Name()
	})
	for _, entry := range entries {
		name := entry.Name()
		switch {
		case entry.Type()&assetLinkModes != 0:
			inv.SkippedLinks++
		case entry.IsDir():
			switch strings.ToLower(name) {
			case "library", "packagecache", "temp", "logs", "obj", ".git", ".svn":
				continue
			}
			isUI := ui || strings.EqualFold(name, "UIPrefabs") || strings.EqualFold(name, "UI Prefabs")
			inv.scan(filepath.Join(dir, name), rel+"/"+name, isUI, depth+1, remaining)
		case entry.Type().IsRegular():
			inv.record(rel+"/"+name, ui)
		}
	}
}
