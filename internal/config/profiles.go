package config

// Profiles are extra sets of aliases (work, personal, ...), one file each.
// config.yaml is the default set and is always loaded. The active profile is
// loaded on top of it and wins when both define the same name.
//
// In the functions below an empty set name means the default set.

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// ProfileSuffix ends the file name of every profile.
const ProfileSuffix = ".aliasly.yaml"

// SpecVersion is the profile file format this build understands.
const SpecVersion = 1

var (
	profileName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
	paramName   = regexp.MustCompile(`^\w+$`)
)

// profileFile is the content of a profile. Anything else in the file, such as
// settings, is ignored so a shared file cannot change how al behaves.
type profileFile struct {
	Version int     `yaml:"version"`
	Aliases []Alias `yaml:"aliases"`
}

// ValidateProfileName checks a profile name, which is also part of a file name.
func ValidateProfileName(name string) error {
	if !profileName.MatchString(name) || name == "default" {
		return fmt.Errorf("invalid profile name %q: use letters, numbers, '-' and '_' (not \"default\")", name)
	}
	return nil
}

// ProfilesDir is where profile files are kept.
func ProfilesDir() string {
	return filepath.Join(GetConfigDir(), "profiles")
}

// ActiveFilePath is the file that records the active profile.
func ActiveFilePath() string {
	return filepath.Join(GetConfigDir(), "active")
}

// SetPath returns the file that holds a set of aliases.
func SetPath(set string) string {
	if set == "" {
		return GetConfigFilePath()
	}
	return filepath.Join(ProfilesDir(), set+ProfileSuffix)
}

// ProfileExists reports whether a profile file is there.
func ProfileExists(name string) bool {
	if ValidateProfileName(name) != nil {
		return false
	}
	_, err := os.Stat(SetPath(name))
	return err == nil
}

// ListProfiles returns the profile names in order.
func ListProfiles() ([]string, error) {
	entries, err := os.ReadDir(ProfilesDir())
	if os.IsNotExist(err) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}

	names := []string{}
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ProfileSuffix)
		if ok && ValidateProfileName(name) == nil {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, nil
}

// ActiveProfile returns the profile in use, or "" for none.
func ActiveProfile() string {
	data, err := os.ReadFile(ActiveFilePath())
	if err != nil {
		return ""
	}
	name := strings.TrimSpace(string(data))
	if !ProfileExists(name) {
		return ""
	}
	return name
}

// UseProfile makes a profile active. "" or "default" turns profiles off.
func UseProfile(name string) error {
	if name == "default" {
		name = ""
	}
	if name != "" && !ProfileExists(name) {
		return fmt.Errorf("profile %q not found", name)
	}
	if err := EnsureConfigDir(); err != nil {
		return err
	}
	return os.WriteFile(ActiveFilePath(), []byte(name+"\n"), 0o644)
}

// CreateProfile makes a new profile, empty or copied from the default set.
func CreateProfile(name string, copyDefault bool) error {
	if err := ValidateProfileName(name); err != nil {
		return err
	}
	if ProfileExists(name) {
		return fmt.Errorf("profile %q already exists", name)
	}
	aliases := []Alias{}
	if copyDefault {
		var err error
		if aliases, err = GetAllAliases(); err != nil {
			return err
		}
	}
	return writeProfile(name, aliases)
}

// DeleteProfile removes a profile file.
func DeleteProfile(name string) error {
	if !ProfileExists(name) {
		return fmt.Errorf("profile %q not found", name)
	}
	return os.Remove(SetPath(name))
}

// ParseProfile reads and checks the content of a profile file.
func ParseProfile(data []byte) ([]Alias, error) {
	var file profileFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	if file.Version > SpecVersion {
		return nil, fmt.Errorf("format version %d is newer than this al understands; run 'al update'", file.Version)
	}

	seen := make(map[string]bool)
	for _, a := range file.Aliases {
		if err := ValidateName(a.Name); err != nil {
			return nil, err
		}
		if seen[a.Name] {
			return nil, fmt.Errorf("alias %q is defined twice", a.Name)
		}
		seen[a.Name] = true
		if strings.TrimSpace(a.Command) == "" {
			return nil, fmt.Errorf("alias %q has no command", a.Name)
		}
		for _, p := range a.Params {
			if !paramName.MatchString(p.Name) {
				return nil, fmt.Errorf("alias %q has an invalid parameter name %q", a.Name, p.Name)
			}
		}
	}
	return file.Aliases, nil
}

// ReadSet returns the aliases of one set.
func ReadSet(set string) ([]Alias, error) {
	if set == "" {
		return GetAllAliases()
	}
	if !ProfileExists(set) {
		return nil, fmt.Errorf("profile %q not found", set)
	}
	data, err := os.ReadFile(SetPath(set))
	if err != nil {
		return nil, err
	}
	aliases, err := ParseProfile(data)
	if err != nil {
		return nil, fmt.Errorf("profile %q: %w", set, err)
	}
	return aliases, nil
}

// Effective returns what the shell sees: the default set plus the active
// profile. A broken profile is reported and skipped, so the rest still works.
func Effective() ([]Alias, error) {
	aliases, err := GetAllAliases()
	if err != nil {
		return nil, err
	}
	active := ActiveProfile()
	if active == "" {
		return aliases, nil
	}
	extra, err := ReadSet(active)
	if err != nil {
		fmt.Fprintf(os.Stderr, "al: %v\n", err)
		return aliases, nil
	}

	index := make(map[string]int)
	for i, a := range aliases {
		index[a.Name] = i
	}
	for _, a := range extra {
		if i, ok := index[a.Name]; ok {
			aliases[i] = a
		} else {
			aliases = append(aliases, a)
		}
	}
	return aliases, nil
}

// FindIn looks up an alias in one set.
func FindIn(set, name string) (Alias, bool) {
	aliases, err := ReadSet(set)
	if err != nil {
		return Alias{}, false
	}
	for _, a := range aliases {
		if a.Name == name {
			return a, true
		}
	}
	return Alias{}, false
}

// AddTo adds an alias to a set.
func AddTo(set string, alias Alias) error {
	if set == "" {
		return AddAlias(alias)
	}
	if err := ValidateName(alias.Name); err != nil {
		return err
	}
	aliases, err := ReadSet(set)
	if err != nil {
		return err
	}
	for _, a := range aliases {
		if a.Name == alias.Name {
			return fmt.Errorf("alias '%s' already exists", alias.Name)
		}
	}
	return writeProfile(set, append(aliases, alias))
}

// UpdateIn replaces an alias in a set.
func UpdateIn(set string, alias Alias) error {
	if set == "" {
		return UpdateAlias(alias)
	}
	aliases, err := ReadSet(set)
	if err != nil {
		return err
	}
	for i, a := range aliases {
		if a.Name == alias.Name {
			aliases[i] = alias
			return writeProfile(set, aliases)
		}
	}
	return fmt.Errorf("alias '%s' not found", alias.Name)
}

// RemoveFrom deletes an alias from a set.
func RemoveFrom(set, name string) error {
	if set == "" {
		return RemoveAlias(name)
	}
	aliases, err := ReadSet(set)
	if err != nil {
		return err
	}
	for i, a := range aliases {
		if a.Name == name {
			return writeProfile(set, append(aliases[:i], aliases[i+1:]...))
		}
	}
	return fmt.Errorf("alias '%s' not found", name)
}

func writeProfile(name string, aliases []Alias) error {
	data, err := yaml.Marshal(profileFile{Version: SpecVersion, Aliases: aliases})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(ProfilesDir(), 0o755); err != nil {
		return err
	}
	return os.WriteFile(SetPath(name), data, 0o644)
}
