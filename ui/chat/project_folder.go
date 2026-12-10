package chat

import (
	"fmt"

	"gocode/internal/projects"
)

// ensureFolder gives a chat without a folder a new one in the projects
// folder, named after the first message.
func (c *ChatTab) ensureFolder(name string) error {
	if c.session.WorkDir != "" {
		return nil
	}
	dir, err := projects.Create(c.projectsDir(), name)
	if err != nil {
		return fmt.Errorf("create the chat project folder: %w", err)
	}
	c.session.WorkDir = dir
	return nil
}

// projectsDir is where new project folders go.
func (c *ChatTab) projectsDir() string {
	return projects.Dir(c.services.Settings.General.ProjectsDir)
}

// folderLabel names the chat's folder, or "Default" while it has none:
// it will get one in the projects folder (Settings → General).
func (c *ChatTab) folderLabel() string {
	if c.session.WorkDir == "" {
		return "Default"
	}
	return shortPath(c.session.WorkDir)
}
