package model

import "testing"

// Every message an agent sends goes through Validate, so it is the hottest
// pure-CPU path on the server.
func BenchmarkEnvelopeValidate(b *testing.B) {
	for _, tc := range []struct{ typ, payload string }{
		{"RESULT", `{"summary":"done","status":"success","artifacts":["a.md","b.md"]}`},
		{"CLAIM", `{"claim_type":"hypothesis","statement":"x","confidence":0.5}`},
		{"STATUS", `{"subject":"task","subject_id":"task-1","state":"working"}`},
	} {
		b.Run(tc.typ, func(b *testing.B) {
			env := baseEnvelope(tc.typ, tc.payload)
			b.ReportAllocs()
			for b.Loop() {
				if err := env.Validate(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
