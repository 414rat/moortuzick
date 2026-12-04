package game

import (
	"fmt"
	"image"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"moortuzick/internal/records"
	"moortuzick/internal/ui"
)

type recordsScreen struct {
	store       *records.Store
	buttons     *ui.ButtonGroup
	highlighted int
}

func newRecords(store *records.Store, highlighted int) *recordsScreen {
	store.Reload()
	s := &recordsScreen{store: store, highlighted: highlighted}
	s.configureButtons()
	return s
}

func (s *recordsScreen) configureButtons() {
	if s.store.Problem() != nil {
		s.buttons = ui.NewButtonGroup((Width-320)/2, 400, 320, 40, 10, "Повторить", "Назад")
	} else {
		s.buttons = ui.NewButtonGroup((Width-320)/2, 458, 320, 40, 0, "Назад")
	}
}

func (s *recordsScreen) Update() action {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return showMenu
	}
	index := s.buttons.Update()
	if index < 0 {
		return noAction
	}
	if s.store.Problem() != nil && index == 0 {
		s.store.Reload()
		s.configureButtons()
		return noAction
	}
	return showMenu
}

func (s *recordsScreen) Draw(dst *ebiten.Image, theme *ui.Theme) {
	problem := ""
	if err := s.store.Problem(); err != nil {
		problem = err.Error()
	}
	theme.DrawRecords(dst, s.store.Entries(), s.highlighted, problem)
	s.buttons.Draw(dst, theme)
	theme.DrawRecordsHint(dst)
}

type recordEntryScreen struct {
	play      *playScreen
	store     *records.Store
	entry     records.Entry
	rank      int
	savedRank int
	name      *ui.TextInput
	buttons   *ui.ButtonGroup
	status    string
	failed    bool
}

func newRecordEntry(play *playScreen, store *records.Store, entry records.Entry, rank int) *recordEntryScreen {
	s := &recordEntryScreen{
		play: play, store: store, entry: entry, rank: rank,
		name:    ui.NewTextInput(image.Rect(Width/2-260, 258, Width/2+260, 308), store.LastPlayerName(), records.NameMaxRunes),
		buttons: ui.NewButtonGroup((Width-320)/2, 360, 320, 42, 10, "Сохранить", "Пропустить"),
		status:  fmt.Sprintf("Имя — до %d символов", records.NameMaxRunes),
	}
	if store.Problem() != nil {
		s.status, s.failed = "Не удалось прочитать рекорды. Попробуйте сохранить ещё раз.", true
	}
	return s
}

func (s *recordEntryScreen) Update() action {
	// The completed run stays frozen; only its defeat palette keeps fading.
	s.play.updateDefeat(1 / float64(ebiten.TPS()))
	previous := s.name.Value()
	s.name.Update()
	if s.name.Value() != previous {
		s.status, s.failed = fmt.Sprintf("Имя — до %d символов", records.NameMaxRunes), false
	}
	button := s.buttons.UpdateMouse()
	if button == 1 || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return showMenu
	}
	if button != 0 && !inpututil.IsKeyJustPressed(ebiten.KeyEnter) && !inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
		return noAction
	}
	if records.NormalizeName(s.name.Value()) == "" {
		s.status, s.failed = "Введите имя игрока.", true
		return noAction
	}
	rank, err := s.store.Submit(s.name.Value(), s.entry)
	if err != nil {
		log.Printf("save record: %v", err)
		s.status, s.failed = "Не удалось сохранить: "+err.Error(), true
		if err == records.ErrNotQualified {
			s.rank = 0
		}
		return noAction
	}
	s.savedRank = rank
	return recordSaved
}

func (s *recordEntryScreen) Draw(dst *ebiten.Image, theme *ui.Theme) {
	s.play.Draw(dst, theme)
	theme.DrawRecordPrompt(dst, s.rank, s.entry, s.status, s.failed)
	s.name.Draw(dst, theme)
	s.buttons.Draw(dst, theme)
}
