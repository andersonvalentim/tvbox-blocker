package lists

import (
	"os"
	"path/filepath"
)

func LoadLocalFiles(dataDir string) (*Parsed, error) {
	out := &Parsed{}
	for _, name := range []string{"allow.txt", "block.txt", "block.cidr"} {
		path := filepath.Join(dataDir, name)
		f, err := os.Open(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		format := "domains"
		if name == "block.cidr" {
			format = "cidr"
		}
		p, err := Parse(f, format)
		_ = f.Close()
		if err != nil {
			return nil, err
		}
		if name == "allow.txt" {
			continue // caller applies allow separately
		}
		out.Domains = append(out.Domains, p.Domains...)
		out.CIDRs = append(out.CIDRs, p.CIDRs...)
	}
	return out, nil
}

func LoadAllowFile(dataDir string) ([]string, error) {
	path := filepath.Join(dataDir, "allow.txt")
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	p, err := Parse(f, "domains")
	if err != nil {
		return nil, err
	}
	return p.Domains, nil
}
