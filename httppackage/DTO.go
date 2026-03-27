package httppackage

import (
	"encoding/json"
	"fmt"
	"time"
)

type CreateBookDTO struct {
	Title     string `json:"title"`
	Author    string `json:"author"`
	Year      int    `json:"year"`
	Genre     string `json:"genre"`
	Available bool   `json:"available"`
}

type ErrorDTO struct {
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

func (e *ErrorDTO) ErrorToString() string {

	str, err := json.MarshalIndent(e, "", "    ")
	if err != nil {
		fmt.Println("unknowed error: ", err)
	}

	return string(str)
}
