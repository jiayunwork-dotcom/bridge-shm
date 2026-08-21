// Package loader 提供多格式传感器数据加载功能。
package loader

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"bridge-shm/internal/signal"
)

// Format 表示支持的输入格式。
type Format int

const (
	FormatLong  Format = iota // label,samplerate,value (标准长格式)
	FormatWide               // 每列一个通道，首行为标签
	FormatSingle             // 单通道：每行一个数值
)

// Options 控制加载行为。
type Options struct {
	Format     Format
	SampleRate float64 // FormatWide/FormatSingle 时的采样率（必须指定）
	Delimiter  rune    // CSV 分隔符，默认逗号
	SkipHeader bool    // 跳过首行
}

// DefaultOptions 返回默认加载选项（长格式 CSV）。
func DefaultOptions() Options {
	return Options{Format: FormatLong, Delimiter: ','}
}

// LoadFile 从文件路径加载传感器数据。
func LoadFile(path string, opts *Options) ([]signal.Series, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	defer f.Close()
	return Load(f, opts)
}

// Load 从 io.Reader 加载传感器数据。
func Load(r io.Reader, opts *Options) ([]signal.Series, error) {
	o := DefaultOptions()
	if opts != nil {
		o = *opts
		if o.Delimiter == 0 {
			o.Delimiter = ','
		}
	}
	switch o.Format {
	case FormatLong:
		return loadLong(r, o)
	case FormatWide:
		return loadWide(r, o)
	case FormatSingle:
		return loadSingle(r, o)
	default:
		return nil, errors.New("unsupported format")
	}
}

func loadLong(r io.Reader, o Options) ([]signal.Series, error) {
	cr := csv.NewReader(r)
	cr.Comma = o.Delimiter
	cr.FieldsPerRecord = 3

	// 跳过或检测 header
	first, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read first row: %w", err)
	}
	isHeader := !isNumeric(first[1])
	byLabel := map[string]*signal.Series{}
	var order []string

	add := func(fields []string) error {
		label := strings.TrimSpace(fields[0])
		sr, e := strconv.ParseFloat(strings.TrimSpace(fields[1]), 64)
		if e != nil {
			return fmt.Errorf("bad samplerate %q: %w", fields[1], e)
		}
		val, e := strconv.ParseFloat(strings.TrimSpace(fields[2]), 64)
		if e != nil {
			return fmt.Errorf("bad value %q: %w", fields[2], e)
		}
		s, ok := byLabel[label]
		if !ok {
			s = &signal.Series{Label: label, SampleRate: sr}
			byLabel[label] = s
			order = append(order, label)
		}
		s.Data = append(s.Data, val)
		return nil
	}

	if !isHeader {
		if err := add(first); err != nil {
			return nil, err
		}
	}
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read: %w", err)
		}
		if err := add(rec); err != nil {
			return nil, err
		}
	}
	result := make([]signal.Series, 0, len(order))
	for _, l := range order {
		result = append(result, *byLabel[l])
	}
	if len(result) == 0 {
		return nil, errors.New("no data")
	}
	return result, nil
}

func loadWide(r io.Reader, o Options) ([]signal.Series, error) {
	cr := csv.NewReader(r)
	cr.Comma = o.Delimiter
	cr.FieldsPerRecord = -1

	// 首行是标签
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if o.SampleRate <= 0 {
		return nil, commitWide(errors.New("wide format requires SampleRate option"))
	}
	series := make([]signal.Series, len(header))
	for i, label := range header {
		series[i] = signal.Series{Label: strings.TrimSpace(label), SampleRate: o.SampleRate}
	}
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		for i := 0; i < len(rec) && i < len(series); i++ {
			v, e := strconv.ParseFloat(strings.TrimSpace(rec[i]), 64)
			if e != nil {
				continue
			}
			series[i].Data = append(series[i].Data, v)
		}
	}
	// 过滤空通道
	var result []signal.Series
	for _, s := range series {
		if len(s.Data) > 0 {
			result = append(result, s)
		}
	}
	if len(result) == 0 {
		return nil, errors.New("no data")
	}
	return result, nil
}

func loadSingle(r io.Reader, o Options) ([]signal.Series, error) {
	if o.SampleRate <= 0 {
		return nil, errors.New("single format requires SampleRate option")
	}
	cr := csv.NewReader(r)
	cr.Comma = o.Delimiter
	cr.FieldsPerRecord = -1

	s := signal.Series{Label: "ch0", SampleRate: o.SampleRate}
	lineNum := 0
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		lineNum++
		if o.SkipHeader && lineNum == 1 {
			continue
		}
		if len(rec) == 0 {
			continue
		}
		v, e := strconv.ParseFloat(strings.TrimSpace(rec[0]), 64)
		if e != nil {
			continue
		}
		s.Data = append(s.Data, v)
	}
	if len(s.Data) == 0 {
		return nil, errors.New("no data")
	}
	return []signal.Series{s}, nil
}

// InferSampleRate 从时间戳列推断采样率（取相邻差值中位数的倒数）。
func InferSampleRate(timestamps []float64) float64 {
	if len(timestamps) < 2 {
		return 0
	}
	diffs := make([]float64, len(timestamps)-1)
	for i := 0; i < len(timestamps)-1; i++ {
		diffs[i] = timestamps[i+1] - timestamps[i]
	}
	// 中位数
	sorted := make([]float64, len(diffs))
	copy(sorted, diffs)
	sortf(sorted)
	median := sorted[len(sorted)/2]
	if median <= 0 {
		return 0
	}
	return 1.0 / median
}

func isNumeric(s string) bool {
	_, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return err == nil
}

func sortf(a []float64) {
	for i := 1; i < len(a); i++ {
		key := a[i]
		j := i - 1
		for j >= 0 && a[j] > key {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = key
	}
}
