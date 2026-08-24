package modal

import (
	"math"
)

// Mode 表示一个模态参数集。
type Mode struct {
	Frequency float64 // 固有频率 (Hz)
	Damping   float64 // 阻尼比
	Amplitude float64 // 模态幅值
	Phase     float64 // 模态相位 (rad)
}

// Superposition 根据模态叠加法合成时域响应。
// t 是时间序列（秒），modes 是各模态参数。
// 每个模态贡献: A * exp(-zeta*wn*t) * cos(wd*t + phi)
// 其中 wn = 2*pi*f, wd = wn*sqrt(1-zeta^2)
func Superposition(t []float64, modes []Mode) []float64 {
	if len(t) == 0 || len(modes) == 0 {
		return nil
	}
	result := make([]float64, len(t))
	for _, m := range modes {
		wn := 2 * math.Pi * m.Frequency
		zeta := m.Damping
		if zeta >= 1 {
			zeta = 0.999 // 欠阻尼近似
		}
		wd := wn * math.Sqrt(1-zeta*zeta)
		for i, ti := range t {
			result[i] += m.Amplitude * math.Exp(-zeta*wn*ti) * math.Cos(wd*ti+m.Phase)
		}
	}
	return result
}

// TimeVector 生成均匀时间序列 [0, dt, 2*dt, ..., (n-1)*dt]。
func TimeVector(n int, sampleRate float64) []float64 {
	if n <= 0 || sampleRate <= 0 {
		return nil
	}
	dt := 1.0 / sampleRate
	t := make([]float64, n)
	for i := range t {
		t[i] = float64(i) * dt
	}
	return t
}

// FreeDecay 生成单模态自由衰减响应。
func FreeDecay(freq, damping, amplitude float64, t []float64) []float64 {
	return Superposition(t, []Mode{{
		Frequency: freq,
		Damping:   damping,
		Amplitude: amplitude,
		Phase:     0,
	}})
}

// ImpulseResponse 计算单自由度系统的单位脉冲响应。
// h(t) = (1/(m*wd)) * exp(-zeta*wn*t) * sin(wd*t)
func ImpulseResponse(freq, damping, mass float64, t []float64) []float64 {
	if len(t) == 0 || mass <= 0 {
		return nil
	}
	wn := 2 * math.Pi * freq
	zeta := damping
	if zeta >= 1 {
		zeta = 0.999
	}
	wd := wn * math.Sqrt(1-zeta*zeta)
	result := make([]float64, len(t))
	scale := 1.0 / (mass * wd)
	for i, ti := range t {
		if ti < 0 {
			continue
		}
		result[i] = scale * math.Exp(-zeta*wn*ti) * math.Sin(wd*ti)
	}
	return result
}

// ModalMass 从频率和刚度估算模态质量：m = k / wn^2。
func ModalMass(freq, stiffness float64) float64 {
	if freq <= 0 {
		return 0
	}
	wn := 2 * math.Pi * freq
	return stiffness / (wn * wn)
}

// ModalStiffness 从频率和质量估算模态刚度：k = m * wn^2。
func ModalStiffness(freq, mass float64) float64 {
	if freq <= 0 || mass <= 0 {
		return 0
	}
	wn := 2 * math.Pi * freq
	return mass * wn * wn
}

// CriticalDamping 返回临界阻尼系数 cc = 2*m*wn。
func CriticalDamping(freq, mass float64) float64 {
	if freq <= 0 || mass <= 0 {
		return 0
	}
	wn := 2 * math.Pi * freq
	return 2 * mass * wn
}
