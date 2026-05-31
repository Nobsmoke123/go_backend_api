package queues

import "log"

type Job struct {
	Type    string                 `json:"type"`
	Payload map[string]interface{} `json:"payload"`
}

var JobQueue = make(chan Job, 100)

func StartWorker() {
	go func() {
		for job := range JobQueue {
			switch job.Type {
			case "welcome_email":
				email := job.Payload["email"].(string)

				log.Printf("Sending email to %s", email)
			}
		}
	}()
}
