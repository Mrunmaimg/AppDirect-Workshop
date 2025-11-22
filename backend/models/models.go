package models

import "time"

// Attendee represents a workshop attendee
type Attendee struct {
	ID           string    `json:"id" firestore:"-"`
	Name         string    `json:"name" firestore:"name"`
	Email        string    `json:"email" firestore:"email"`
	Designation  string    `json:"designation" firestore:"designation"`
	RegisteredAt time.Time `json:"registeredAt" firestore:"registeredAt"`
}

// Speaker represents a workshop speaker
type Speaker struct {
	ID        string   `json:"id" firestore:"-"`
	Name      string   `json:"name" firestore:"name"`
	PhotoURL  string   `json:"photoUrl" firestore:"photoUrl"`
	Bio       string   `json:"bio" firestore:"bio"`
	SessionIDs []string `json:"sessionIds" firestore:"sessionIds"`
}

// Session represents a workshop session
type Session struct {
	ID          string `json:"id" firestore:"-"`
	Title       string `json:"title" firestore:"title"`
	Time        string `json:"time" firestore:"time"`
	Description string `json:"description" firestore:"description"`
	SpeakerID   string `json:"speakerId" firestore:"speakerId"`
	Speaker     *Speaker `json:"speaker,omitempty" firestore:"-"`
}

// SessionWithSpeaker includes speaker details
type SessionWithSpeaker struct {
	Session
	Speaker *Speaker `json:"speaker"`
}

// CountResponse represents a count response
type CountResponse struct {
	Count int `json:"count"`
}

// DesignationCount represents count by designation
type DesignationCount struct {
	Designation string `json:"designation"`
	Count       int    `json:"count"`
}

