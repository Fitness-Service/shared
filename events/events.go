package events

import "time"

type UserCreatedEvent struct {
	UserID        string    `json:"user_id"`
	Email         string    `json:"email"`
	Weight        float64   `json:"weight"`
	Height        float64   `json:"height"`
	Age           int       `json:"age"`
	Gender        string    `json:"gender"`
	ActivityLevel string    `json:"activity_level"`
	Goal          string    `json:"goal"`
	Timestamp     time.Time `json:"timestamp"`
}

type MealLoggedEvent struct {
	UserID    string    `json:"user_id"`
	RecipeID  string    `json:"recipe_id"`
	Calories  int       `json:"calories"`
	Protein   float64   `json:"protein"`
	Fats      float64   `json:"fats"`
	Carbs     float64   `json:"carbs"`
	Timestamp time.Time `json:"timestamp"`
}

type WorkoutCompletedEvent struct {
	UserID    string    `json:"user_id"`
	Calories  int       `json:"calories"`
	Duration  int       `json:"duration_minutes"`
	Exercises []string  `json:"exercises"`
	Timestamp time.Time `json:"timestamp"`
}
