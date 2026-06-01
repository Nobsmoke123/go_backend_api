package queues

const (
	MaxRetries = 3
)

type Job struct {
	JobId      string                 `json:"job_id"`
	Type       string                 `json:"type"`
	Payload    map[string]interface{} `json:"payload"`
	RetryCount int                    `json:"retry_count"`
}

var JobQueue = make(chan Job, 100)

// func StartWorker() {
// 	go func() {
// 		for job := range JobQueue {
// 			switch job.Type {
// 			case "welcome_email":
// 				email := job.Payload["email"].(string)

// 				log.Printf("Sending email to %s", email)
// 			}
// 		}
// 	}()
// }
