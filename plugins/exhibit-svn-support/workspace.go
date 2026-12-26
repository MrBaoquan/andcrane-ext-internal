package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/MrBaoquan/himind-extensions/sdk/capability"
)

type agentProject struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type agentWorkspaceBinding struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	Path      string `json:"path"`
}

type agentWorkspace struct {
	Revision   string                  `json:"revision"`
	Projects   []agentProject          `json:"projects"`
	Workspaces []agentWorkspaceBinding `json:"workspaces"`
}

func loadAgentWorkspace(ctx context.Context) (agentWorkspace, error) {
	var s agentWorkspace
	if err := capability.Invoke(ctx, "workspace.registry.project.list", struct{}{}, &s); err != nil {
		return agentWorkspace{}, err
	}
	invalid := errors.New("Agent 项目或目录绑定不完整")
	if strings.TrimSpace(s.Revision) == "" || s.Projects == nil || s.Workspaces == nil {
		return agentWorkspace{}, invalid
	}
	projects, dirs := map[string]bool{}, map[string]bool{}
	for _, p := range s.Projects {
		if strings.TrimSpace(p.ID) == "" || strings.TrimSpace(p.Name) == "" || projects[p.ID] {
			return agentWorkspace{}, invalid
		}
		projects[p.ID] = true
	}
	for _, d := range s.Workspaces {
		if !projects[d.ProjectID] || strings.TrimSpace(d.ID) == "" || dirs[d.ID] || strings.TrimSpace(d.Path) == "" {
			return agentWorkspace{}, invalid
		}
		dirs[d.ID] = true
	}
	return s, nil
}

func (s agentWorkspace) activeProject(id string) (agentProject, error) {
	for _, p := range s.Projects {
		if p.ID == id && p.Status == "active" {
			return p, nil
		}
	}
	return agentProject{}, errors.New("请选择有权访问的在用项目")
}

func localPath(path string) bool {
	return filepath.IsAbs(path) && !strings.HasPrefix(filepath.ToSlash(path), "//")
}

func safeDirectory(path string) bool {
	if !localPath(path) {
		return false
	}
	clean := filepath.Clean(path)
	// Avoid traversing symlinks or junctions when reading registered folders.
	for current := clean; ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return false
		}
		if filepath.Dir(current) == current {
			break
		}
	}
	return true
}

func (s agentWorkspace) directories(projectID string) []agentWorkspaceBinding {
	var dirs []agentWorkspaceBinding
	for _, d := range s.Workspaces {
		if d.ProjectID == projectID && localPath(d.Path) {
			dirs = append(dirs, d)
		}
	}
	return dirs
}

type choice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type projectChoice struct {
	choice
	Directories []choice `json:"directories"`
}

// Never expose the host's registry snapshot or full paths to this view.
func (s agentWorkspace) choices() []projectChoice {
	projects := []projectChoice{}
	for _, p := range s.Projects {
		if p.Status != "active" {
			continue
		}
		out := projectChoice{choice{p.ID, p.Name}, []choice{}}
		for _, d := range s.directories(p.ID) {
			out.Directories = append(out.Directories, choice{d.ID, filepath.Base(d.Path)})
		}
		projects = append(projects, out)
	}
	return projects
}
