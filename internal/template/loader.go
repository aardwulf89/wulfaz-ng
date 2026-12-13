package template

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"wulfaz/internal/entity"

	"github.com/sblinch/kdl-go"
	"github.com/sblinch/kdl-go/document"
)

// LoadContentDir loads every template kind under root (units, items,
// encounters, routes) and validates the result. The app and the simulator
// both load content this way (spec J).
func LoadContentDir(root string) (*Registry, error) {
	reg := NewRegistry()
	loads := []struct {
		dir  string
		load func(string, *Registry) error
	}{
		{"units", LoadUnitsFromDir},
		{"items", LoadItemsFromDir},
		{"encounters", LoadEncountersFromDir},
		{"routes", LoadRoutesFromDir},
	}
	for _, l := range loads {
		if err := l.load(filepath.Join(root, l.dir), reg); err != nil {
			return nil, fmt.Errorf("load %s templates: %w", l.dir, err)
		}
	}
	if err := LoadKeywordsFile(filepath.Join(root, "keywords.kdl"), reg); err != nil {
		return nil, fmt.Errorf("load keywords: %w", err)
	}
	if err := ValidateContent(reg); err != nil {
		return nil, fmt.Errorf("validate templates: %w", err)
	}
	return reg, nil
}

// LoadKeywordsFile loads the keyword texts in path: one node per keyword,
// keyword "<id>" name="…" text="…". Unknown and repeated ids are errors.
func LoadKeywordsFile(path string, reg *Registry) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading keywords file: %w", err)
	}
	doc, err := kdl.Parse(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("parsing KDL: %w", err)
	}
	filename := filepath.Base(path)
	seen := map[entity.Keyword]bool{}
	for _, node := range doc.Nodes {
		if nodeName(node) != "keyword" {
			continue
		}
		id := ""
		if len(node.Arguments) > 0 {
			id, _ = node.Arguments[0].Value.(string)
		}
		k, ok := entity.ParseKeyword(id)
		if !ok {
			return &ParseError{File: filename, Node: "keyword", Message: fmt.Sprintf("unknown keyword %q", id)}
		}
		if seen[k] {
			return &ParseError{File: filename, Node: "keyword", Message: fmt.Sprintf("duplicate keyword %q", id)}
		}
		seen[k] = true
		reg.RegisterKeyword(k, KeywordText{
			Name: getOptStringProp(node, "name", ""),
			Text: getOptStringProp(node, "text", ""),
		})
	}
	return nil
}

// LoadUnitsFromDir loads KDL unit template files from a directory and
// registers them with a Registry. Each .kdl file may contain multiple units.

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
