package keyring

import "testing"

func TestTamperAndCancel(t *testing.T) {
	s, p := fixture(t)
	a := Action{Operation: "add", Name: "personal", Provider: "npm"}
	p.answers = []string{pass, pass}
	if _, err := s.run(t.Context(), a); err != errDialog {
		t.Fatal("expected cancelled credential entry")
	}
	if v, err := s.view(); err != nil || v.Initialized {
		t.Fatal("cancellation created a vault")
	}
	p.answers = []string{pass, pass, fake}
	if _, err := s.run(t.Context(), a); err != nil {
		t.Fatal(err)
	}
	state, err := s.db.load()
	if err != nil {
		t.Fatal(err)
	}
	state.entries[0].Provider = "GitHub"
	if _, err := state.unlock(pass); err != errUnlock {
		t.Fatal("accepted provider substitution")
	}
	state.entries[0].Provider = "npm"
	state.encrypted[len(state.encrypted)-1] ^= 1
	if _, err := state.unlock(pass); err != errUnlock {
		t.Fatal("accepted modified ciphertext")
	}
}
