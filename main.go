package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) != 4 {
		log.Fatalf("usage: %s USER_ID COURSE_ID DEADLINE", os.Args[0])
	}
	learner := Learner{ID: os.Args[1], CourseID: os.Args[2], Deadline: os.Args[3]}
	client, err := NewConsentClient(nil)
	if err != nil {
		log.Fatal(err)
	}
	check, err := client.Check(learner.ID, "essential")
	if err != nil {
		log.Fatal(err)
	}
	var result struct {
		Result bool `json:"result"`
	}
	if err := json.Unmarshal(check.Data, &result); err != nil {
		log.Fatal(err)
	}
	decision := DecideDelivery(learner, result.Result)
	output, err := json.MarshalIndent(decision, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(output))
}
