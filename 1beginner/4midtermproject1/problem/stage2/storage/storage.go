package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"gitlab.com/golangdojo/bootcamp/1beginner/4midtermproject1/problem/stage2/tasks"
	"io/ioutil"
	"os"
	"sort"
	"strings"
)

var mode = Test

type Mode int

const (
	Prod Mode = iota
	Test
	TestDataFilePath = "/Users/wallace/goworkspace/src/golangdojo.com/golangdojo/bootcamp/1beginner/4midtermproject1/problem/stage2/storage/test_data.json"
	DBFilePath       = "/Users/wallace/goworkspace/src/golangdojo.com/golangdojo/bootcamp/1beginner/4midtermproject1/problem/stage2/storage/storage.json"
)

type JsonDB interface {
	SelectLastTaskID() int
	SelectEpics() []tasks.Epic
	SelectEpic(epicID int) (tasks.Epic, bool)
	SelectStories(epicID int) []tasks.Story
	SelectStory(storyID int) (tasks.Story, bool)
	UpsertEpic(epic tasks.Epic) (tasks.Epic, error)
	UpsertStory(story tasks.Story) (tasks.Story, error)
	DeleteEpic(epicID int) error
	DeleteStory(storyID int) error
}

type JsonDBImpl struct {
	cached tasks.Tasks
}

func NewTasksDB() (JsonDB, error) {
	db := JsonDBImpl{
		cached: tasks.Tasks{
			LastTaskID: tasks.NewTaskID,
			Epics: map[int]tasks.Epic{},
			Stories: map[int]tasks.Story{},
		},
	}
	var loadedTasks tasks.Tasks
	var err error
	switch mode {
	case Prod:
		loadedTasks, err = db.loadTasks()
	case Test:
		loadedTasks, err = db.loadTestTasks()
	}
	if err != nil {
		fmt.Println("Error loading tasks", err)
		return &JsonDBImpl{
			cached: tasks.Tasks{
				LastTaskID: tasks.NewTaskID,
				Epics: map[int]tasks.Epic{},
				Stories: map[int]tasks.Story{},
			},
		}, err
	}

	db.cached = loadedTasks
	return &db, nil
}

func (db *JsonDBImpl) loadTestTasks() (tasks.Tasks, error) {
	return db.loadTasksByPath(TestDataFilePath)
}

func (db *JsonDBImpl) loadTasks() (tasks.Tasks, error) {
	return db.loadTasksByPath(DBFilePath)
}

func (db *JsonDBImpl) loadTasksByPath(path string) (tasks.Tasks, error) {
	emptyTasks := tasks.Tasks{
		LastTaskID: tasks.NewTaskID,
		Epics: map[int]tasks.Epic{},
		Stories: map[int]tasks.Story{},
	}
	emptyTasksJson, err := json.Marshal(emptyTasks)

	if _, err := os.Stat(path); err != nil {
		err = ioutil.WriteFile(DBFilePath, emptyTasksJson, os.ModePerm)
		if err != nil {
			fmt.Println("Error creating new storage.json", err)
			return emptyTasks, err
		}
	}

	content, err := ioutil.ReadFile(path)
	if err != nil {
		fmt.Println("Error when opening file: ", err)
		return emptyTasks, errors.New("error when opening file")
	}

	if len(strings.Trim(string(content), " ")) == 0 {
		err = ioutil.WriteFile(DBFilePath, emptyTasksJson, os.ModePerm)
		if err != nil {
			fmt.Println("Error initializing empty storage.json", err)
			return emptyTasks, err
		}
		content, err = ioutil.ReadFile(path)
		if err != nil {
			fmt.Println("Error reading initialized storage.json", err)
			return emptyTasks, err
		}
	}

	var payload tasks.Tasks
	err = json.Unmarshal(content, &payload)
	if err != nil {
		fmt.Println("Error during unmarshal(): ", err)
		return emptyTasks, errors.New("error during unmarshall")
	}

	return payload, nil
}

func (db *JsonDBImpl) saveTasks(tasks tasks.Tasks) error {
	tasksJson, err := json.Marshal(tasks)
	if err != nil {
		fmt.Println("Error marshalling tasks to be saved", err)
		return err
	}
	err = ioutil.WriteFile(DBFilePath, tasksJson, os.ModePerm)
	if err != nil {
		fmt.Println("Error writing tasks to be saved", err)
		return err
	}
	return nil
}

func (db *JsonDBImpl) SelectLastTaskID() int {
	return db.cached.LastTaskID
}

func (db *JsonDBImpl) SelectEpics() []tasks.Epic {
	return getValuesSortedByKeys(db.cached.Epics)
}

func (db *JsonDBImpl) SelectEpic(epicID int) (tasks.Epic, bool) {
	epic, exists := db.cached.Epics[epicID]
	return epic, exists
}

func (db *JsonDBImpl) SelectStories(epicID int) []tasks.Story {
	epic := db.cached.Epics[epicID]
	epicStories := make(map[int]tasks.Story)
	for _, epicStoryID := range epic.StoryIDs {
		epicStories[epicStoryID] = db.cached.Stories[epicStoryID]
	}
	return getValuesSortedByKeys(epicStories)
}

func (db *JsonDBImpl) SelectStory(storyID int) (tasks.Story, bool) {
	story, exists := db.cached.Stories[storyID]
	return story, exists
}

func (db *JsonDBImpl) UpsertEpic(epic tasks.Epic) (tasks.Epic, error) {
	if epic.ID == tasks.NewTaskID {
		db.cached.LastTaskID++
		epic.ID = db.cached.LastTaskID
	}
	db.cached.Epics[epic.ID] = epic
	return epic, db.invalidateCache()
}

func (db *JsonDBImpl) UpsertStory(story tasks.Story) (tasks.Story, error) {
	if story.ID == tasks.NewTaskID {
		db.cached.LastTaskID++
		story.ID = db.cached.LastTaskID
	}
	db.cached.Stories[story.ID] = story
	return story, db.invalidateCache()
}

func (db *JsonDBImpl) DeleteEpic(epicID int) error {
	delete(db.cached.Epics, epicID)
	return db.invalidateCache()
}

func (db *JsonDBImpl) DeleteStory(storyID int) error {
	delete(db.cached.Stories, storyID)
	return db.invalidateCache()
}

func getValuesSortedByKeys[T any](m map[int]T) []T {
	keys := make([]int, 0, len(m))
	for key := range m{
		keys = append(keys, key)
	}
	sort.Ints(keys)

	sortedValues := make([]T, 0, len(m))
	for _, key := range keys {
		sortedValues = append(sortedValues, m[key])
	}
	return sortedValues
}

func (db *JsonDBImpl) invalidateCache() error {
	err := db.saveTasks(db.cached)
	if err != nil {
		fmt.Println("Error saving tasks", err)
		return err
	}
	reloaded, err := db.loadTasks()
	if err != nil {
		fmt.Println("Error loading tasks", err)
		return err
	}

	db.cached = reloaded
	return nil
}