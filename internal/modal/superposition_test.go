package modal

import (
	"math"
	"testing"
)

func TestSuperposition_SingleMode(t *testing.T) {
	tvec := TimeVector(100, 100)
	modes := []Mode{{Frequency: 5, Damping: 0.02, Amplitude: 1.0, Phase: 0}}
	resp := Superposition(tvec, modes)
	if resp == nil {
		t.Fatal("nil response")
	}
	if len(resp) != 100 {
		t.Fatalf("expected 100 samples, got %d", len(resp))
	}
	if math.Abs(resp[0]-1.0) > 0.001 {
		t.Errorf("resp[0] expected ~1.0, got %f", resp[0])
	}
	if math.Abs(resp[99]) >= math.Abs(resp[0]) {
		t.Error("response should decay over time")
	}
}

func TestSuperposition_MultiMode(t *testing.T) {
	tvec := TimeVector(200, 200)
	modes := []Mode{
		{Frequency: 2, Damping: 0.01, Amplitude: 1.0, Phase: 0},
		{Frequency: 8, Damping: 0.05, Amplitude: 0.5, Phase: math.Pi / 4},
	}
	resp := Superposition(tvec, modes)
	if resp == nil {
		t.Fatal("nil response")
	}
	expected := 1.0 + 0.5*math.Cos(math.Pi/4)
	if math.Abs(resp[0]-expected) > 0.01 {
		t.Errorf("resp[0] expected ~%f, got %f", expected, resp[0])
	}
}

func TestSuperposition_Empty(t *testing.T) {
	if Superposition(nil, []Mode{{Frequency: 1}}) != nil {
		t.Error("nil time should return nil")
	}
	if Superposition([]float64{0, 0.1}, nil) != nil {
		t.Error("nil modes should return nil")
	}
}

func TestTimeVector(t *testing.T) {
	tv := TimeVector(5, 10)
	expected := []float64{0, 0.1, 0.2, 0.3, 0.4}
	for i, v := range expected {
		if math.Abs(tv[i]-v) > 1e-10 {
			t.Errorf("tv[%d]=%f, want %f", i, tv[i], v)
		}
	}
}

func TestTimeVector_Invalid(t *testing.T) {
	if TimeVector(0, 10) != nil {
		t.Error("n=0 should return nil")
	}
	if TimeVector(5, 0) != nil {
		t.Error("sr=0 should return nil")
	}
}

func TestFreeDecay(t *testing.T) {
	tvec := TimeVector(64, 64)
	resp := FreeDecay(4, 0.03, 2.0, tvec)
	if resp == nil {
		t.Fatal("nil response")
	}
	// t=0: 2.0 * cos(0) = 2.0
	if math.Abs(resp[0]-2.0) > 0.01 {
		t.Errorf("resp[0] expected 2.0, got %f", resp[0])
	}
}

func TestImpulseResponse(t *testing.T) {
	tvec := TimeVector(128, 128)
	h := ImpulseResponse(5, 0.02, 1.0, tvec)
	if h == nil {
		t.Fatal("nil impulse response")
	}
	// t=0: sin(0)=0
	if math.Abs(h[0]) > 0.001 {
		t.Errorf("h[0] should be ~0, got %f", h[0])
	}
	maxVal := 0.0
	for _, v := range h {
		if v > maxVal {
			maxVal = v
		}
	}
	if maxVal <= 0 {
		t.Error("impulse response should have positive peak")
	}
}

func TestModalMass(t *testing.T) {
	// k=100, f=1/(2pi)*sqrt(100/m)=1/(2pi)*10 → m=100/(2*pi*f)^2
	m := ModalMass(5, 100)
	expected := 100.0 / (4 * math.Pi * math.Pi * 25)
	if math.Abs(m-expected) > 0.001 {
		t.Errorf("ModalMass: got %f, want %f", m, expected)
	}
}

func TestModalStiffness(t *testing.T) {
	k := ModalStiffness(5, 1.0)
	expected := 4 * math.Pi * math.Pi * 25
	if math.Abs(k-expected) > 0.01 {
		t.Errorf("ModalStiffness: got %f, want %f", k, expected)
	}
}

func TestCriticalDamping(t *testing.T) {
	cc := CriticalDamping(5, 1.0)
	expected := 2 * 2 * math.Pi * 5
	if math.Abs(cc-expected) > 0.01 {
		t.Errorf("CriticalDamping: got %f, want %f", cc, expected)
	}
}
