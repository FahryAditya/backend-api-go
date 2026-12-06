package pkg

import "math"

// ExamScoreResult holds deterministic grading metrics for a submitted exam session.
type ExamScoreResult struct {
	Score           float64 `json:"score"`
	CorrectCount    int     `json:"correctCount"`
	WrongCount      int     `json:"wrongCount"`
	UnansweredCount int     `json:"unansweredCount"`
	TotalQuestions  int     `json:"totalQuestions"`
	IsPassed        bool    `json:"isPassed"`
}

// QuestionKey holds the question ID and its correct option IDs.
type QuestionKey struct {
	SoalID       string
	CorrectOptID string
}

// StudentAnswer holds a student's chosen option ID for a question.
type StudentAnswer struct {
	SoalID    string
	PilihanID *string
}

// CalculateExamScore computes deterministic multiple-choice scores against answer keys.
func CalculateExamScore(questions []QuestionKey, answers []StudentAnswer, kkm float64) ExamScoreResult {
	total := len(questions)
	if total == 0 {
		total = 1
	}

	answerMap := make(map[string]string, len(answers))
	for _, a := range answers {
		if a.PilihanID != nil && *a.PilihanID != "" {
			answerMap[a.SoalID] = *a.PilihanID
		}
	}

	var correct, wrong int
	for _, q := range questions {
		chosen, answered := answerMap[q.SoalID]
		if !answered {
			continue
		}
		if q.CorrectOptID != "" && chosen == q.CorrectOptID {
			correct++
		} else {
			wrong++
		}
	}

	rawScore := (float64(correct) / float64(total)) * 100.0
	score := math.Round(rawScore*10) / 10

	unanswered := max(0, total-(correct+wrong))
	return ExamScoreResult{
		Score:           score,
		CorrectCount:    correct,
		WrongCount:      wrong,
		UnansweredCount: unanswered,
		TotalQuestions:  total,
		IsPassed:        score >= kkm,
	}
}
