package template

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sblinch/kdl-go"
	"github.com/sblinch/kdl-go/document"
)

// LoadUnitsFromDir and LoadItemsFromDir load KDL template files from
// directories and register them with a Registry. Each .kdl file may
// contain multiple unit or item definitions.

// LoadUnitsFromDir loads all .kdl files from dir and registers unit templates.
func LoadUnitsFromDir(dir string, reg *Registry) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("reading units directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".kdl") {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		if err := loadUnitsFromFile(path, reg); err != nil {
			return fmt.Errorf("loading %s: %w", entry.Name(), err)
		}
	}

	return nil
}

// LoadItemsFromDir loads all .kdl files from dir and registers item templates.
func LoadItemsFromDir(dir string, reg *Registry) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("reading items directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".kdl") {
			continue
		}

		path := filepath.Join(dir, entry.Name())
		if err := loadItemsFromFile(path, reg); err != nil {
			return fmt.Errorf("loading %s: %w", entry.Name(), err)
		}
	}

	return nil
}

// loadUnitsFromFile parses a single KDL file and registers any unit nodes.
func loadUnitsFromFile(path string, reg *Registry) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}

	doc, err := kdl.Parse(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("parsing KDL: %w", err)
	}

	filename := filepath.Base(path)
	for _, node := range doc.Nodes {
		if nodeName(node) != "unit" {
			continue
		}

		unit, err := parseUnit(node, filename)
		if err != nil {
			return err
		}
		line, ok, err := parseUnitLine(node, filename)
		if err != nil {
			return err
		}
		if ok {
			reg.RegisterLine(unit.ID, line)
		}

		reg.RegisterUnit(unit.ID, unit)
	}

	return nil
}

// loadItemsFromFile parses a single KDL file and registers any item nodes.
func loadItemsFromFile(path string, reg *Registry) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}

	doc, err := kdl.Parse(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("parsing KDL: %w", err)
	}

	filename := filepath.Base(path)
	for _, node := range doc.Nodes {
		if nodeName(node) != "item" {
			continue
		}

		item, err := parseItem(node, filename)
		if err != nil {
			return err
		}

		reg.RegisterItem(item.ID, item)
	}

	return nil
}

// LoadEncountersFromDir loads all .kdl files from dir and registers encounter templates.
func LoadEncountersFromDir(dir string, reg *Registry) error {
	return loadNodesFromDir(dir, "encounter", func(node *document.Node, filename string) error {
		enc, err := parseEncounter(node, filename)
		if err != nil {
			return err
		}
		reg.RegisterEncounter(enc)
		return nil
	})
}

// LoadEventsFromDir loads all .kdl files from dir and registers event templates.
func LoadEventsFromDir(dir string, reg *Registry) error {
	return loadNodesFromDir(dir, "event", func(node *document.Node, filename string) error {
		ev, err := parseEvent(node, filename)
		if err != nil {
			return err
		}
		reg.RegisterEvent(ev)
		return nil
	})
}

// loadNodesFromDir calls handle for every top-level node named name in each
// .kdl file of dir.
func loadNodesFromDir(dir, name string, handle func(*document.Node, string) error) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("reading %s directory: %w", name, err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".kdl") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return fmt.Errorf("loading %s: reading file: %w", entry.Name(), err)
		}
		doc, err := kdl.Parse(bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("loading %s: parsing KDL: %w", entry.Name(), err)
		}
		for _, node := range doc.Nodes {
			if nodeName(node) != name {
				continue
			}
			if err := handle(node, entry.Name()); err != nil {
				return fmt.Errorf("loading %s: %w", entry.Name(), err)
			}
		}
	}
	return nil
}
