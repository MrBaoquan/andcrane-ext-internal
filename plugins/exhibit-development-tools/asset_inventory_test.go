package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func putAsset(t *testing.T, root, rel string) {
	t.Helper()
	name := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestInspectProjectAssetInventory(t *testing.T) {
	root := t.TempDir()
	t.Setenv("UNITY_MCP_STATUS_DIR", root)
	for _, path := range []string{
		"Assets/Resources/UI Prefabs/Windows/二级/详情.PREFAB", "Assets/UIPrefabs/首页.prefab",
		"Assets/NotUIPrefabs/展台.prefab", "Assets/StreamingAssets/开场.MP4",
		"Assets/音效.ogg", "Assets/展开.anim", "Assets/图.png",
		"Assets/首页.prefab.meta", "Assets/Library/缓存.mp4", "Library/导入.mp4", "Packages/外部.prefab",
	} {
		putAsset(t, root, path)
	}
	result, err := inspectProject(root)
	if err != nil {
		t.Fatal(err)
	}
	inv, ok := result["asset_inventory"].(assetInventory)
	if !ok || result["schema_version"] != "exhibit-unity-project-inspection.v1" || result["mcp"] == nil {
		t.Fatalf("missing inspection fields: %+v", result)
	}
	if inv.UIPrefabs.Count != 2 || !slices.Equal(inv.UIPrefabs.Samples, []string{
		"Assets/Resources/UI Prefabs/Windows/二级/详情.PREFAB", "Assets/UIPrefabs/首页.prefab",
	}) || inv.OtherPrefabs.Count != 1 || inv.Videos.Count != 1 ||
		!slices.Equal(inv.Videos.Samples, []string{"Assets/StreamingAssets/开场.MP4"}) ||
		inv.Audio.Count != 1 || inv.Animations.Count != 1 || inv.Images.Count != 1 ||
		inv.ScanTruncated || inv.ReadErrors != 0 || !strings.Contains(inv.Hint, "复用") {
		t.Fatalf("unexpected inventory: %+v", inv)
	}
}

func TestAssetInventoryLimits(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "Assets")
	if inv := inspectAssets(dir, 10); inv.ReadErrors == 0 || inv.ScanTruncated {
		t.Fatalf("missing Assets: %+v", inv)
	}
	putAsset(t, root, "Assets/empty.meta")
	if inv := inspectAssets(dir, 10); inv.ReadErrors != 0 || inv.Hint != "" {
		t.Fatalf("empty project: %+v", inv)
	}
	for i := 9; i >= 0; i-- {
		putAsset(t, root, fmt.Sprintf("Assets/视频/%d.mp4", i))
	}
	inv := inspectAssets(dir, 12)
	if inv.Videos.Count != 10 || !inv.Videos.Truncated || len(inv.Videos.Samples) != 8 ||
		inv.Videos.Samples[0] != "Assets/视频/0.mp4" || inv.ScanTruncated || inv.ReadErrors != 0 {
		t.Fatalf("sample limit: %+v", inv)
	}
	first, _ := json.Marshal(inv)
	second, _ := json.Marshal(inspectAssets(dir, 12))
	if string(first) != string(second) || strings.Contains(string(first), "9.mp4") {
		t.Fatalf("unstable or oversized result: %s / %s", first, second)
	}
	if partial := inspectAssets(dir, 11); !partial.ScanTruncated || partial.ReadErrors != 0 || partial.Videos.Count != 0 {
		t.Fatalf("scan limit: %+v", partial)
	}
}

func TestAssetInventoryPrioritizesWindowsAndVideo(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 9; i++ {
		putAsset(t, root, fmt.Sprintf("Assets/ui prefabs/Buttons/%d.prefab", i))
	}
	putAsset(t, root, "Assets/ui prefabs/Windows/详情.prefab")
	putAsset(t, root, "Assets/StreamingAssets/原片.mov")
	putAsset(t, root, "Assets/Art/图.png")
	inv := inspectAssets(filepath.Join(root, "Assets"), 16)
	if inv.UIPrefabs.Count != 10 || !inv.UIPrefabs.Truncated || len(inv.UIPrefabs.Samples) != 8 ||
		inv.UIPrefabs.Samples[0] != "Assets/ui prefabs/Windows/详情.prefab" ||
		inv.Videos.Count != 1 || !inv.ScanTruncated || inv.Images.Count != 0 {
		t.Fatalf("page or video crowded out: %+v", inv)
	}
}

func TestAssetInventorySkipsLinks(t *testing.T) {
	root := t.TempDir()
	putAsset(t, root, "Library/outside.mp4")
	putAsset(t, root, "Assets/local.mp4")
	dir := filepath.Join(root, "Assets")
	target := filepath.Join(root, "Library")
	check := func(t *testing.T, link string) {
		t.Helper()
		inv := inspectAssets(dir, 10)
		if inv.Videos.Count != 1 || inv.SkippedLinks == 0 || inv.ReadErrors != 0 {
			t.Fatalf("followed nested link: %+v", inv)
		}
		if got := inspectAssets(link, 10); got.Videos.Count != 0 || got.SkippedLinks != 1 {
			t.Fatalf("followed Assets link: %+v", got)
		}
	}
	if runtime.GOOS == "windows" {
		t.Run("junction", func(t *testing.T) {
			cmd := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", "Assets\\junction", "Library")
			cmd.Dir = root
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("mklink: %v %s", err, out)
			}
			check(t, filepath.Join(dir, "junction"))
		})
	}
	t.Run("symlink", func(t *testing.T) {
		link := filepath.Join(dir, "linked")
		if err := os.Symlink(target, link); err != nil {
			t.Skipf("cannot create symlink: %v", err)
		}
		if err := os.Symlink(filepath.Join(target, "outside.mp4"), filepath.Join(dir, "linked.mp4")); err != nil {
			t.Fatal(err)
		}
		check(t, link)
	})
}
