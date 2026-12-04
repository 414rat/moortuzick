// Package records persists the local leaderboard and the last submitted name.
package records

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	Limit        = 10
	NameMaxRunes = 24
	fileVersion  = 3
)

var ErrNotQualified = errors.New("результат больше не входит в топ-10")

type Entry struct {
	Name            string    `json:"name"`
	Score           uint64    `json:"score"`
	SurvivalSeconds uint64    `json:"survival_seconds"`
	PlayedAt        time.Time `json:"played_at"`
}

type savedData struct {
	Version                int     `json:"version"`
	LastPlayerName         string  `json:"last_player_name"`
	Entries                []Entry `json:"entries"`
	LegacyDamageEntries    []Entry `json:"legacy_damage_entries,omitempty"`
	LegacyKillCountEntries []Entry `json:"legacy_kill_count_entries,omitempty"`
}

type Store struct {
	path    string
	data    savedData
	problem error
}

// Open only reads existing data. The directory is created on the first save.
func Open() *Store {
	s := &Store{}
	s.Reload()
	return s
}

func (s *Store) Reload() error {
	s.problem = s.load()
	return s.problem
}

func (s *Store) load() error {
	if s.path == "" {
		directory, err := os.UserConfigDir()
		if err != nil {
			return fmt.Errorf("папка настроек пользователя: %w", err)
		}
		s.path = filepath.Join(directory, "Moortuzick", "records.json")
	}
	encoded, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		s.data = savedData{Version: fileVersion}
		return nil
	}
	if err != nil {
		return fmt.Errorf("чтение рекордов: %w", err)
	}
	var data savedData
	if err := json.Unmarshal(encoded, &data); err != nil {
		return fmt.Errorf("формат рекордов: %w", err)
	}
	switch data.Version {
	case 1:
		// Preserve previous scoring systems separately from damage-weighted kills.
		// The migration reaches disk only with the next saved run.
		data.LegacyDamageEntries = data.Entries
		data.Entries = nil
	case 2:
		data.LegacyKillCountEntries = data.Entries
		data.Entries = nil
	case fileVersion:
	default:
		return fmt.Errorf("неподдерживаемая версия рекордов: %d", data.Version)
	}
	data.Version = fileVersion
	data.LastPlayerName = NormalizeName(data.LastPlayerName)
	valid := data.Entries[:0]
	for _, entry := range data.Entries {
		entry.Name = NormalizeName(entry.Name)
		if entry.Name != "" {
			valid = append(valid, entry)
		}
	}
	data.Entries = valid
	slices.SortStableFunc(data.Entries, compare)
	data.Entries = data.Entries[:min(len(data.Entries), Limit)]
	s.data = data
	return nil
}

func (s *Store) Problem() error { return s.problem }

func (s *Store) LastPlayerName() string { return s.data.LastPlayerName }

func (s *Store) Entries() []Entry { return slices.Clone(s.data.Entries) }

// Exact ties retain the existing records ahead of the incoming run.
func (s *Store) Rank(entry Entry) int {
	rank := 1
	for _, previous := range s.data.Entries {
		if compare(previous, entry) <= 0 {
			rank++
		}
	}
	return rank
}

// Submit commits the name and result together, and updates memory only after a
// successful write so retries cannot add the same result twice.
func (s *Store) Submit(name string, entry Entry) (int, error) {
	if s.problem != nil {
		if err := s.Reload(); err != nil {
			return 0, err
		}
	}
	name = NormalizeName(name)
	if name == "" {
		return 0, errors.New("введите имя игрока")
	}
	rank := s.Rank(entry)
	if rank > Limit {
		return 0, ErrNotQualified
	}
	entry.Name = name
	candidate := savedData{
		Version: fileVersion, LastPlayerName: name,
		Entries:                append(slices.Clone(s.data.Entries), entry),
		LegacyDamageEntries:    slices.Clone(s.data.LegacyDamageEntries),
		LegacyKillCountEntries: slices.Clone(s.data.LegacyKillCountEntries),
	}
	slices.SortStableFunc(candidate.Entries, compare)
	candidate.Entries = candidate.Entries[:min(len(candidate.Entries), Limit)]
	if err := s.write(candidate); err != nil {
		return 0, err
	}
	s.data = candidate
	return rank, nil
}

func (s *Store) write(data savedData) error {
	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	directory := filepath.Dir(s.path)
	if err := os.MkdirAll(directory, 0700); err != nil {
		return fmt.Errorf("создание папки рекордов: %w", err)
	}
	file, err := os.CreateTemp(directory, "records-*.tmp")
	if err != nil {
		return fmt.Errorf("создание файла рекордов: %w", err)
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(append(encoded, '\n')); err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("запись рекордов: %w", err)
	}
	if err := os.Rename(file.Name(), s.path); err != nil {
		return fmt.Errorf("сохранение рекордов: %w", err)
	}
	return nil
}

func compare(a, b Entry) int {
	if a.Score > b.Score {
		return -1
	}
	if a.Score < b.Score {
		return 1
	}
	if a.SurvivalSeconds > b.SurvivalSeconds {
		return -1
	}
	if a.SurvivalSeconds < b.SurvivalSeconds {
		return 1
	}
	return 0
}

func NormalizeName(name string) string {
	var result []rune
	for _, char := range name {
		if unicode.IsSpace(char) {
			char = ' '
		} else if !unicode.IsPrint(char) {
			continue
		}
		result = append(result, char)
	}
	result = []rune(strings.Join(strings.Fields(string(result)), " "))
	if len(result) > NameMaxRunes {
		result = result[:NameMaxRunes]
	}
	return strings.TrimSpace(string(result))
}
