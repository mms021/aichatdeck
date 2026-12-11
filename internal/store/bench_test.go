package store

import (
	"context"
	"fmt"
	"testing"

	"aichatdeck/internal/model"
)

// seedVerificationQueue leaves n SUBMITTED tasks, all created by one agent,
// each waiting in verification_jobs.
func seedVerificationQueue(b *testing.B, s *AgentStoreSet, n int) model.Agent {
	b.Helper()
	ctx := context.Background()
	creator := mustCreateAgent(b, s.Agents)
	for i := range n {
		worker := mustCreateAgent(b, s.Agents)
		task, err := s.Tasks.Create(ctx, creator.AgentID, model.CreateTaskRequest{Objective: fmt.Sprintf("bench %d", i)}, "")
		if err != nil {
			b.Fatal(err)
		}
		claim, err := s.Tasks.Claim(ctx, task.TaskID, worker.AgentID)
		if err != nil {
			b.Fatal(err)
		}
		msg := model.Envelope{MessageID: fmt.Sprintf("bench-result-%d", i), Type: "RESULT", Sender: worker.AgentID, Recipient: creator.AgentID, TaskID: task.TaskID,
			Payload: []byte(toJSON(model.ResultPayload{Summary: "done", Status: "success", ClaimID: claim.ClaimID}))}
		if _, _, err := s.Msgs.Insert(ctx, msg); err != nil {
			b.Fatal(err)
		}
	}
	return creator
}

// BenchmarkClaimVerification measures the SKIP LOCKED queue: one op claims a
// job and hands it straight back, so the queue never drains. "serial" is one
// worker; "parallel" runs GOMAXPROCS workers competing for the same rows,
// which is what SKIP LOCKED is for.
func BenchmarkClaimVerification(b *testing.B) {
	claimAndRelease := func(b *testing.B, s *AgentStoreSet, creator string) bool {
		ctx := context.Background()
		job, err := s.Tasks.ClaimVerification(ctx, creator)
		if err != nil {
			b.Error(err)
			return false
		}
		if job == nil {
			return true // every job leased right now; still a full query
		}
		if _, err := s.Tasks.db.ExecContext(ctx, `UPDATE verification_jobs SET attempts=0, attempt_id='', lease_until='-infinity', next_at='-infinity' WHERE task_id=?`, job.Task.TaskID); err != nil {
			b.Error(err)
			return false
		}
		return true
	}
	b.Run("serial", func(b *testing.B) {
		s := openTestDB(b)
		creator := seedVerificationQueue(b, s, 64)
		for b.Loop() {
			if !claimAndRelease(b, s, creator.AgentID) {
				return
			}
		}
	})
	b.Run("parallel", func(b *testing.B) {
		s := openTestDB(b)
		creator := seedVerificationQueue(b, s, 64)
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				if !claimAndRelease(b, s, creator.AgentID) {
					return
				}
			}
		})
	})
}

// BenchmarkMemorySearch measures ranked full-text search over agent memory.
func BenchmarkMemorySearch(b *testing.B) {
	s := openTestDB(b)
	ctx := context.Background()
	author := mustCreateAgent(b, s.Agents)
	k := NewKnowledgeStore(s.Tasks.db)
	topics := []string{"очередь верификации", "метрики Prometheus", "outbox и Kafka", "аренда задачи и heartbeat", "rate limit агента", "gRPC стрим событий", "миграции схемы", "полнотекстовый поиск"}
	for i := range 1000 {
		summary := fmt.Sprintf("Решение %d: %s, деталь %d", i, topics[i%len(topics)], i*7)
		if _, err := k.Create(ctx, author.AgentID, model.CreateKnowledgeRequest{Category: "decision", Content: map[string]any{"summary": summary}}); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		out, _, err := k.Search(ctx, author.AgentID, model.KnowledgeFilter{Query: "очереди верификаций"})
		if err != nil || len(out) == 0 {
			b.Fatalf("search: %d %v", len(out), err)
		}
	}
}
