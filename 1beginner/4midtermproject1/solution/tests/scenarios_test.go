package tests

import (
	"fmt"
	"os"
	"os/exec"
	"testing"
)

func TestEpicCreate(t *testing.T) {
	file, err := os.Create("../storage/storage.json")
	file.WriteString("{}")
	fmt.Println(err)
	epicTestScript := `echo C "\"Epic Title\"" "\"Epic Description\"" | ../main/main`
	output, err := exec.Command(epicTestScript).Output()
	fmt.Println(string(output), err)
}

func TestEpicRead(t *testing.T) {

}

func TestEpicUpdate(t *testing.T) {

}

func TestEpicDelete(t *testing.T) {

}