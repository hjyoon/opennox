package opennox

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/opennox/libs/env"
	"github.com/opennox/xwis"
)

const westwoodProfileLimit = 128

type westwoodProfile struct {
	Name  string `json:"name"`
	Token string `json:"apgar"` // Empty for a temporary guest login.
}

type westwoodProfiles struct {
	Country  int                 `json:"country"`
	Selected string              `json:"selected"`
	Saved    []westwoodProfile   `json:"saved"`
	Chat     westwoodChatOptions `json:"chat,omitzero"`
}

type westwoodChatOptions struct {
	Filter       bool `json:"filter,omitempty"`
	HideFromFind bool `json:"hide_from_find,omitempty"`
	IgnorePages  bool `json:"ignore_pages,omitempty"`
}

func westwoodProfilesPath() string {
	if env.IsE2E() {
		return ""
	}
	return filepath.Join(filepath.Dir(configPath), "westwood-logins.json")
}

func loadWestwoodProfiles(path string) (westwoodProfiles, error) {
	var profiles westwoodProfiles
	if path == "" {
		return profiles, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return profiles, nil
	}
	if err != nil {
		return profiles, err
	}
	if err := json.Unmarshal(data, &profiles); err != nil {
		return westwoodProfiles{}, errors.New("invalid Westwood login file")
	}
	profiles.Saved = slices.DeleteFunc(profiles.Saved, func(p westwoodProfile) bool {
		return !xwis.ValidLoginName(p.Name) || !xwis.ValidPasswordToken(p.Token)
	})
	profiles.Saved = profiles.Saved[:min(len(profiles.Saved), westwoodProfileLimit)]
	return profiles, nil
}

// remember returns false for a new login that can only use temporary slot 129.
func (p *westwoodProfiles) remember(profile westwoodProfile, save bool) bool {
	i := slices.IndexFunc(p.Saved, func(old westwoodProfile) bool { return strings.EqualFold(old.Name, profile.Name) })
	if i < 0 && len(p.Saved) >= westwoodProfileLimit {
		return false
	}
	if !save {
		if i >= 0 {
			p.Saved = slices.Delete(p.Saved, i, i+1)
		}
		p.Selected = ""
		return true
	}
	p.Selected = profile.Name
	if i >= 0 {
		p.Saved[i] = profile
	} else {
		p.Saved = append(p.Saved, profile)
	}
	return true
}

func (p westwoodProfiles) save(path string) error {
	if path == "" {
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".westwood-logins-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(p)
	closeErr := f.Close()
	if err := errors.Join(err, closeErr); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
