package main

import "testing"

func TestDecideDeliveryRequiresConsent(t *testing.T) {
	learner := Learner{ID: "learner-17", CourseID: "algebra-1", Deadline: "2026-11-15"}
	tests := []struct {
		name    string
		consent bool
		allowed bool
		reason  string
	}{
		{name: "grant permits delivery", consent: true, allowed: true, reason: "consent granted; deliver through 2026-11-15"},
		{name: "revoke stops delivery", consent: false, allowed: false, reason: "consent required before course delivery"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := DecideDelivery(learner, test.consent)
			if got.Allowed != test.allowed || got.Reason != test.reason {
				t.Fatalf("got %#v", got)
			}
		})
	}
}
