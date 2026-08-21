package damage

import (
	"math"
	"testing"

	"bridge-shm/internal/signal"
)

func TestFrequencyShiftIndex(t *testing.T) {
	fsi := FrequencyShiftIndex(10, 9)
	if math.Abs(fsi-0.1) > 0.001 {
		t.Errorf("expected 0.1, got %f", fsi)
	}
}

func TestFrequencyShiftIndex_NoDamage(t *testing.T) {
	fsi := FrequencyShiftIndex(10, 10)
	if fsi != 0 {
		t.Errorf("no damage should be 0, got %f", fsi)
	}
}

func TestFrequencyShiftIndex_ZeroBaseline(t *testing.T) {
	if FrequencyShiftIndex(0, 5) != 0 {
		t.Error("zero baseline should return 0")
	}
}

func TestMACValue_Identical(t *testing.T) {
	mode := []float64{1, 2, 3, 4, 5}
	mac := MACValue(mode, mode)
	if math.Abs(mac-1.0) > 0.001 {
		t.Errorf("identical modes MAC should be 1, got %f", mac)
	}
}

func TestMACValue_Orthogonal(t *testing.T) {
	a := []float64{1, 0, 0}
	b := []float64{0, 1, 0}
	mac := MACValue(a, b)
	if math.Abs(mac) > 0.001 {
		t.Errorf("orthogonal modes MAC should be 0, got %f", mac)
	}
}

func TestMACValue_Empty(t *testing.T) {
	if MACValue(nil, []float64{1}) != 0 {
		t.Error("empty should return 0")
	}
}

func TestCOMACValue(t *testing.T) {
	modesRef := [][]float64{
		{1, 2, 3, 4},
		{4, 3, 2, 1},
	}
	modesDam := [][]float64{
		{1, 2, 3, 4},
		{4, 3, 2, 1},
	}
	comac := COMACValue(modesRef, modesDam)
	if comac == nil {
		t.Fatal("nil COMAC")
	}
	for i, c := range comac {
		if math.Abs(c-1.0) > 0.001 {
			t.Errorf("comac[%d]=%f, expected 1", i, c)
		}
	}
}

func TestRMSChangeRatio(t *testing.T) {
	ref := signal.Series{Data: []float64{1, 1, 1, 1}}
	cur := signal.Series{Data: []float64{2, 2, 2, 2}}
	ratio := RMSChangeRatio(ref, cur)
	// ref RMS = 1, cur RMS = 2, ratio = (2-1)/1 = 1
	if math.Abs(ratio-1.0) > 0.001 {
		t.Errorf("expected ratio=1.0, got %f", ratio)
	}
}

func TestCurvatureIndex(t *testing.T) {
	ref := []float64{0, 1, 2, 3, 4}
	cur := []float64{0, 1, 2.5, 3, 4} // 中间有变形
	idx := CurvatureIndex(ref, cur, 1.0)
	if idx == nil {
		t.Fatal("nil curvature index")
	}
	maxIdx := 0
	for i, v := range idx {
		if v > idx[maxIdx] {
			maxIdx = i
		}
	}
	if maxIdx != 1 { // idx[1] 对应原始位置 2
		t.Errorf("max curvature change expected at index 1, got %d", maxIdx)
	}
}

func TestFlexibilityChange(t *testing.T) {
	fc := FlexibilityChange(10, 9)
	// 1/81 - 1/100 > 0
	if fc <= 0 {
		t.Errorf("frequency drop should give positive flexibility change, got %f", fc)
	}
}

func TestDamageIndex(t *testing.T) {
	indicators := []Indicator{
		{Name: "FSI", Value: 0.1},
		{Name: "MAC", Value: 0.05},
	}
	weights := []float64{1.0, 2.0}
	di := DamageIndex(indicators, weights)
	// (0.1*1 + 0.05*2) / (1+2) = 0.2/3 ≈ 0.0667
	expected := 0.2 / 3.0
	if math.Abs(di-expected) > 0.001 {
		t.Errorf("damage index expected %f, got %f", expected, di)
	}
}

func TestDamageIndex_Empty(t *testing.T) {
	if DamageIndex(nil, nil) != 0 {
		t.Error("empty should return 0")
	}
}
