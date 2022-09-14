package renderer

import (
	"errors"
	"fmt"
	"gitlab.com/golangdojo/bootcamp/1beginner/4midtermproject1/problem/stage2/tasks"
)

type Navigator interface {
	show() error
	navigate() error
}

type NavigatorImpl struct {
	CurrentPage Page
}

func (n *NavigatorImpl) show() error {
	n.CurrentPage.show()
	return nil
}

func (n *NavigatorImpl) createEpic() error {
	// Todo
	n.CurrentPage = newEpicList()
	return nil
}

func (n *NavigatorImpl) viewEpicDetails() error {
	// Todo
	var epic tasks.Epic
	var epicStories []tasks.Story
	n.CurrentPage = newEpicDetails(epic, epicStories)
	return nil
}

func (n *NavigatorImpl) updateEpic() error {
	// Todo
	var updatedEpic tasks.Epic
	var updatedEpicStories []tasks.Story
	n.CurrentPage = newEpicDetails(updatedEpic, updatedEpicStories)
	return nil
}

func (n *NavigatorImpl) removeEpic() error {
	// Todo
	n.CurrentPage = newEpicList()
	return nil
}

func (n *NavigatorImpl) createEpicStory() error {
	// Todo
	var updatedEpic tasks.Epic
	var updatedEpicStories []tasks.Story
	n.CurrentPage = newEpicDetails(updatedEpic, updatedEpicStories)
	return nil
}

func (n *NavigatorImpl) storyDetails() error {
	// Todo
	var epic tasks.Epic
	var epicStory tasks.Story
	n.CurrentPage = newStoryDetails(epic, epicStory)
	return nil
}

func (n *NavigatorImpl) updateEpicStory() error {
	// Todo
	var updatedEpic tasks.Epic
	var updatedEpicStory tasks.Story
	n.CurrentPage = newStoryDetails(updatedEpic, updatedEpicStory)
	return nil
}

func (n *NavigatorImpl) removeEpicStory() error {
	// Todo
	var updatedEpic tasks.Epic
	var updatedEpicStories []tasks.Story
	n.CurrentPage = newEpicDetails(updatedEpic, updatedEpicStories)
	return nil
}

func (n *NavigatorImpl) navigate() error {
	fmt.Println("Please select an option:")
	var input string
	_, err := fmt.Scan(&input)
	if err != nil {
		return err
	}
	switch n.CurrentPage.(type) {
	case EpicList:
		switch input {
		case "C":
			return n.createEpic()
		case "D":
			return n.viewEpicDetails()
		default:
			fmt.Println("Please select from available options.")
		}
	case EpicDetails:
		switch input {
		case "P":
			n.CurrentPage = newEpicList()
		case "U":
			return n.updateEpic()
		case "R":
			return n.removeEpic()
		case "C":
			return n.createEpicStory()
		case "D":
			return n.storyDetails()
		default:
			fmt.Println("Please select from available options.")
		}
	case StoryDetails:
		storyDetails, ok := n.CurrentPage.(StoryDetails)
		if !ok {
			return errors.New("error asserting EpicDetails")
		}

		switch input {
		case "P":
			n.CurrentPage = newEpicDetails(storyDetails.E, R.db.SelectStories(storyDetails.E.ID))
		case "U":
			return n.updateEpicStory()
		case "R":
			return n.removeEpicStory()
		default:
			fmt.Println("Please select from available options.")
		}
	}
	return nil
}