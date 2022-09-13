package renderer

import (
	"gitlab.com/golangdojo/bootcamp/1beginner/4midtermproject1/problem/stage2/tasks"
)

type Screen interface {
	show()
}

type Buttons struct {
	DisplayText []string
}

type EpicList struct {
	Bs Buttons
}

func (s EpicList) show() {
	// todo
}

func newEpicList() EpicList {
	el := EpicList{
		Bs: epicListButtons,
	}
	return el
}

var epicListButtons = Buttons {
	DisplayText: []string {
		"[C] Create an Epic",
		"[D] Details on an Epic",
	},
}

type EpicDetails struct {
	E tasks.Epic
	Ss []tasks.Story
	Bs Buttons
}

func (e EpicDetails) show() {
	// todo
}

func newEpicDetails(e tasks.Epic, ss []tasks.Story) EpicDetails {
	ed := EpicDetails{
		E: e,
		Ss: ss,
		Bs: epicDetailsButtons,
	}
	return ed
}

var epicDetailsButtons = Buttons {
	DisplayText: []string {
		"[P] Previous Page",
		"[U] Update Epic",
		"[R] Remove Epic",
		"[C] Create a Story",
		"[D] Details on a Story",
	},
}

type StoryDetails struct {
	E tasks.Epic
	S tasks.Story
	Bs Buttons
}

func (s StoryDetails) show() {
	// todo
}

func newStoryDetails(e tasks.Epic, s tasks.Story) StoryDetails {
	sd := StoryDetails{
		E: e,
		S: s,
		Bs: storyDetailsButtons,
	}
	return sd
}

var storyDetailsButtons = Buttons {
	DisplayText: []string {
		"[P] Previous Page",
		"[U] Update Story",
		"[R] Remove Story",
	},
}
