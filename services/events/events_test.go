// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package events

import (
	"testing"
	"time"
)

func TestPublishReachesEverySubscriber(t *testing.T) {
	b := New()
	one, endOne := b.Subscribe()
	two, endTwo := b.Subscribe()
	defer endOne()
	defer endTwo()

	b.Publish(Event{Kind: KindRequest})

	for i, ch := range []<-chan Event{one, two} {
		select {
		case e := <-ch:
			if e.Kind != KindRequest || e.At.IsZero() {
				t.Errorf("subscriber %d got %+v", i, e)
			}
		case <-time.After(time.Second):
			t.Fatalf("subscriber %d got nothing", i)
		}
	}
}

// TestSlowSubscriberDoesNotBlock checks that a subscriber that reads nothing
// loses events rather than holding up Publish.
func TestSlowSubscriberDoesNotBlock(t *testing.T) {
	b := New()
	_, end := b.Subscribe()
	defer end()

	done := make(chan struct{})
	go func() {
		for range buffer * 4 {
			b.Publish(Event{Kind: KindRequest})
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Publish blocked on a subscriber that reads nothing")
	}
}

func TestEndClosesAndUnsubscribes(t *testing.T) {
	b := New()
	ch, end := b.Subscribe()
	if b.Subscribers() != 1 {
		t.Fatalf("Subscribers() = %d, want 1", b.Subscribers())
	}
	end()
	end() // twice is harmless

	if _, open := <-ch; open {
		t.Error("channel still open after end")
	}
	if b.Subscribers() != 0 {
		t.Errorf("Subscribers() = %d, want 0", b.Subscribers())
	}
	b.Publish(Event{Kind: KindChanged}) // must not panic on a closed channel
}
