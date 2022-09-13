package renderer

import (
	"fmt"
	"gitlab.com/golangdojo/bootcamp/1beginner/4midtermproject1/problem/stage2/storage"
)

var R Renderer

type Renderer struct {
	db storage.JsonDB
	n  Navigator
}

func init() {
	db, err := storage.NewTasksDB()
	if err != nil {
		fmt.Println("Error initializing initialize db")
	}

	R = Renderer{
		db: db,
		n: &NavigatorImpl{
			CurrentScreen: newEpicList(),
		},
	}
}

func (r Renderer) Render() error {
	for {
		err := r.n.show()
		if err != nil {
			return err
		}

		err = r.n.navigate()
		if err != nil {
			return err
		}
	}
}