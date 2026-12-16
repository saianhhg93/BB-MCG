package rtmp

import (
	"testing"
	"time"
)

func TestSkillTemplateCacheTracking(t *testing.T) {
	if !IsEmbeddedSWFSkillID(7050) {
		t.Fatalf("expected skill 7050 to be marked as embedded in SWF")
	}
	if IsEmbeddedSWFSkillID(7065) {
		t.Fatalf("expected skill 7065 to be marked as non-embedded post-SWF")
	}
	if IsEmbeddedSWFSkillID(7074) {
		t.Fatalf("expected skill 7074 to be marked as non-embedded post-SWF")
	}
	if IsEmbeddedSWFSkillID(72005) {
		t.Fatalf("expected skill 72005 to be marked as non-embedded post-SWF")
	}

	conn := NewConnection(1, nil, nil, nil)
	if !conn.HasLoadedSkillTemplate(7050) {
		t.Fatalf("expected embedded skill 7050 to be treated as loaded")
	}
	if conn.HasLoadedSkillTemplate(7065) {
		t.Fatalf("expected post-SWF skill 7065 not to be loaded initially")
	}

	done := make(chan bool, 1)
	go func() {
		done <- conn.WaitForSkillTemplateLoaded(7065, 500*time.Millisecond)
	}()

	time.Sleep(20 * time.Millisecond)
	conn.MarkSkillTemplateLoaded(7065)

	if !<-done {
		t.Fatalf("expected WaitForSkillTemplateLoaded(7065) to succeed after MarkSkillTemplateLoaded")
	}
	if !conn.HasLoadedSkillTemplate(7065) {
		t.Fatalf("expected skill 7065 to be cached")
	}
}
