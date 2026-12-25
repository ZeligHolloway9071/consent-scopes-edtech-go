package main

import "fmt"

type Learner struct {
	ID       string
	CourseID string
	Deadline string
}

type DeliveryDecision struct {
	LearnerID string
	CourseID  string
	Allowed   bool `json:"allowed"`
	Reason    string
}

func DecideDelivery(learner Learner, consentGranted bool) DeliveryDecision {
	decision := DeliveryDecision{LearnerID: learner.ID, CourseID: learner.CourseID, Allowed: consentGranted}
	if consentGranted {
		decision.Reason = fmt.Sprintf("consent granted; deliver through %s", learner.Deadline)
	} else {
		decision.Reason = "consent required before course delivery"
	}
	return decision
}
