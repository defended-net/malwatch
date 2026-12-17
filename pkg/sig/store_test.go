// © Roscoe Skeens <rskeens@defended.net>
// SPDX-License-Identifier: AGPL-3.0-or-later

package sig

import (
	"sync"
	"testing"

	"github.com/defended-net/malwatch/pkg/boot/env"
)

func TestAcquireNil(t *testing.T) {
	curr.Store(nil)

	if _, got := Acquire(); got == nil {
		t.Fatalf("unexpected acquire success")
	}
}

func TestAcquireReplace(t *testing.T) {
	tests := map[string]struct {
		input int
	}{
		"one": {
			input: 1,
		},

		"many": {
			input: 8,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var (
				wg   sync.WaitGroup
				done = make(chan struct{})
			)

			env, err := env.Mock(t.Name(), t.TempDir())
			if err != nil {
				t.Fatalf("env mock err %v", err)
			}

			if err := Mock(env, true); err != nil {
				t.Fatalf("sig mock err %v", err)
			}

			defer func() {
				close(done)

				wg.Wait()
			}()

			for range test.input {
				wg.Add(1)

				go func() {
					defer wg.Done()

					for {
						select {
						case <-done:
							return

						default:
						}

						sigs, err := Acquire()
						if err != nil {
							t.Errorf("acquire err %v", err)

							return
						}

						sigs.Release()
					}
				}()
			}

			for idx := range 5000 {
				if got := Set(env.Paths.Sigs.Yrc, uint64(idx)); got != nil {
					t.Fatalf("set err %v", got)
				}
			}
		})
	}
}

func TestSetErr(t *testing.T) {
	if got := Set("/dev/null/not-exist", 0); got == nil {
		t.Fatalf("unexpected set success")
	}
}
