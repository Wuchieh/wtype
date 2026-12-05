package wtype_test

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/wuchieh/wtype"
)

func TestStringSlice(t *testing.T) {
	a := "abcdefg"

	if wtype.StringSlice(a, -1) != "g" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, -2) != "fg" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, -3) != "efg" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, -4) != "defg" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, -5) != "cdefg" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, -6) != "bcdefg" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, -7) != "abcdefg" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, 0) != a {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, 1) != "bcdefg" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, 2) != "cdefg" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, 3) != "defg" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, 4) != "efg" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, 5) != "fg" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, 6) != "g" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, 1, 3) != "bc" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, 1, 99) != "bcdefg" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, -2, -1) != "f" {
		t.Error("StringSlice error")
	}

	if wtype.StringSlice(a, -2, 99) != "fg" {
		t.Error("StringSlice error")
	}

	str := wtype.NewString("你好世界")

	if str.Slice(1, 2).String() != "好" {
		t.Error("StringSlice error")
	}
}

func TestStructStringTrim(t *testing.T) {
	type user struct {
		Name string
		Next *user
	}

	/*	toJson := func(u *user) string {
			b, _ := json.Marshal(u)
			return string(b)
		}
	*/
	u := &user{
		Name: " Alice ",
		Next: &user{
			Name: " Bob ",
			Next: &user{
				Name: " Charlie ",
				Next: &user{
					Name: " Dave ",
				},
			},
		},
	}

	wtype.StructStringTrim(&u)

	tempU := u

	for tempU != nil {
		if strings.Contains(tempU.Name, " ") {
			t.Error("StructStringTrim error")
		}

		tempU = tempU.Next
	}

	u2 := &user{
		Name: " Alice ",
	}

	u2.Next = u2

	wtype.StructStringTrim(&u2)

	if u2 != u2.Next || u2.Next.Next.Name != "Alice" {
		t.Error("StructStringTrim error")
	}
}

func TestSliceToMap(t *testing.T) {
	type user struct {
		ID   int
		Name string
		Age  int
	}

	users := []user{
		{
			ID:   1,
			Name: "Alice",
			Age:  35,
		},
		{
			ID:   2,
			Name: "Bob",
			Age:  28,
		},
		{
			ID:   3,
			Name: "Charlie",
			Age:  14,
		},
	}

	m := wtype.SliceToMap(users, func(i int, u user) int {
		return u.ID
	})

	if m[1].Name != "Alice" {
		t.Error("SliceToMap error")
	}

	if m[2].Name != "Bob" {
		t.Error("SliceToMap error")
	}

	if m[3].Name != "Charlie" {
		t.Error("SliceToMap error")
	}
}

func TestSliceConvert(t *testing.T) {
	t.Run("converter", func(t *testing.T) {
		s := []int{1, 2, 3}
		got := wtype.SliceConvert(s, strconv.Itoa)

		if !slices.Equal(got, []string{"1", "2", "3"}) {
			t.Fatalf("SliceConvert error: got %v", got)
		}

		// The result must be independent of the input slice.
		s[0] = 100
		if got[0] != "1" {
			t.Error("SliceConvert error: result aliases input")
		}
	})

	t.Run("nil converter", func(t *testing.T) {
		type userID int

		s := []userID{1, 2, 3}
		got := wtype.SliceConvert[userID, int](s, nil)

		if !slices.Equal(got, []int{1, 2, 3}) {
			t.Fatalf("SliceConvert error: got %v", got)
		}

		// A nil converter reinterprets the slice header, so the backing array
		// is shared instead of copied.
		if unsafe.Pointer(unsafe.SliceData(got)) != unsafe.Pointer(unsafe.SliceData(s)) {
			t.Error("SliceConvert error: nil converter should not copy")
		}

		if len(got) != len(s) || cap(got) != cap(s) {
			t.Error("SliceConvert error: len or cap changed")
		}

		s[0] = 42
		if got[0] != 42 {
			t.Error("SliceConvert error: backing array is not shared")
		}
	})

	t.Run("empty", func(t *testing.T) {
		if got := wtype.SliceConvert([]int{}, strconv.Itoa); got == nil || len(got) != 0 {
			t.Errorf("SliceConvert error: empty input returned %#v", got)
		}

		if got := wtype.SliceConvert[int, int](nil, nil); got != nil {
			t.Errorf("SliceConvert error: nil input with nil converter returned %#v", got)
		}
	})
}

func TestSliceConvert2(t *testing.T) {
	t.Run("converter", func(t *testing.T) {
		s := []int{0, 1, 2, 3, 4}
		got := wtype.SliceConvert2(s, func(i, v int) (string, bool) {
			if v%2 != 0 {
				return "", false
			}
			return strconv.Itoa(i) + ":" + strconv.Itoa(v), true
		})

		if !slices.Equal(got, []string{"0:0", "2:2", "4:4"}) {
			t.Fatalf("SliceConvert2 error: got %v", got)
		}

		// The result must be independent of the input slice.
		s[0] = 100
		if got[0] != "0:0" {
			t.Error("SliceConvert2 error: result aliases input")
		}
	})

	t.Run("nil converter", func(t *testing.T) {
		type userID int

		s := []userID{1, 2, 3}
		got := wtype.SliceConvert2[userID, int](s, nil)

		if !slices.Equal(got, []int{1, 2, 3}) {
			t.Fatalf("SliceConvert2 error: got %v", got)
		}

		if unsafe.Pointer(unsafe.SliceData(got)) != unsafe.Pointer(unsafe.SliceData(s)) {
			t.Error("SliceConvert2 error: nil converter should not copy")
		}

		if len(got) != len(s) || cap(got) != cap(s) {
			t.Error("SliceConvert2 error: len or cap changed")
		}

		s[0] = 42
		if got[0] != 42 {
			t.Error("SliceConvert2 error: backing array is not shared")
		}
	})

	t.Run("empty", func(t *testing.T) {
		f := func(int, int) (int, bool) { return 0, true }

		if got := wtype.SliceConvert2([]int{}, f); got == nil || len(got) != 0 {
			t.Errorf("SliceConvert2 error: empty input returned %#v", got)
		}

		if got := wtype.SliceConvert2[int, int](nil, nil); got != nil {
			t.Errorf("SliceConvert2 error: nil input with nil converter returned %#v", got)
		}
	})
}

func TestSlicePointConvert(t *testing.T) {
	slice := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	slice2 := wtype.SliceUnPointConvert(wtype.SlicePointConvert(slice))

	for i := range slice2 {
		if slice2[i] != slice[i] {
			t.Error("SlicePointConvert error")
		}
	}
}

func TestSliceUnPointConvert(t *testing.T) {
	slice := []string{"a", "b", "c", "d", "e", "f", "g", "h"}
	slice2 := wtype.SliceUnPointConvert(wtype.SlicePointConvert(slice))

	for i := range slice2 {
		if slice2[i] != slice[i] {
			t.Error("SlicePointConvert error")
		}
	}
}

func TestDoShared(t *testing.T) {
	type data struct {
		do    int
		start int
		end   int
	}
	var result data
	key := time.Now().String() + "base"
	fn := func() int {
		num, err := wtype.DoShared(key, func() (int, error) {
			result.do++
			time.Sleep(time.Second)
			return 0, nil
		})
		if err != nil {
			return 0
		}
		return num
	}

	var wg sync.WaitGroup
	runTime := 10
	wg.Add(runTime)
	for range runTime {
		go func() {
			defer wg.Done()
			result.start++
			fn()
			result.end++
		}()
	}

	wg.Wait()

	if result.do != 1 {
		t.Error("do time error", result.do)
	}

	if result.start != runTime {
		t.Error("start time error")
	}

	if result.end != runTime {
		t.Error("end time error")
	}
}

func TestDoSharedChan(t *testing.T) {
	key := time.Now().String() + "chan"

	fn := func() <-chan wtype.SharedChanResult[int] {
		return wtype.DoSharedChan(key, func() (int, error) {
			time.Sleep(time.Second)
			return 0, nil
		})
	}

	var wg sync.WaitGroup
	runTime := 10
	wg.Add(runTime)
	for range runTime {
		go func() {
			defer wg.Done()
			result := <-fn()
			if (result.Val + 1) != 1 {
				t.Error("DoSharedChan error")
			}
		}()
	}

	wg.Wait()
}

func TestDoSharedForget(t *testing.T) {
	type data struct {
		do    int
		start int
		end   int
	}
	var result data
	key := time.Now().String() + "forget"
	fn := func() int {
		num, err := wtype.DoShared(key, func() (int, error) {
			result.do++
			time.Sleep(time.Second)
			return 0, nil
		})
		if err != nil {
			return 0
		}
		return num
	}

	var wg sync.WaitGroup
	runTime := 10
	wg.Add(runTime)
	for range runTime {
		go func() {
			defer wg.Done()
			result.start++
			wtype.DoSharedForget(key)
			fn()
			result.end++
		}()

		time.Sleep(time.Millisecond)
	}

	wg.Wait()

	if result.do <= 1 {
		t.Error("do time error", result.do)
	}

	if result.start != runTime {
		t.Error("start time error")
	}

	if result.end != runTime {
		t.Error("end time error")
	}
}

func TestFallback(t *testing.T) {
	var data []string
	data2 := make([]string, 0)

	if fmt.Sprintf("%p", wtype.Fallback(data, data2)) != fmt.Sprintf("%p", data2) {
		t.Error("Fallback error")
	}
}

func TestStack(t *testing.T) {
	test := func() []byte {
		return wtype.Stack(0)
	}

	f := func() {
		stack := test()
		fmt.Println(*(*string)(unsafe.Pointer(&stack)))
	}

	f()
}

func TestDoShared2(t *testing.T) {
	start := time.Now()
	runTime := 0
	temp := func() string {
		result, _ := wtype.DoShared2(func() (string, error) {
			time.Sleep(time.Second)
			runTime++
			return strconv.Itoa(runTime), nil
		})
		return result
	}

	var wg sync.WaitGroup

	for range 10 {
		wg.Go(func() {
			if data := temp(); data != "1" {
				t.Error("DoShared2 error: need:1 get:", data)
			}
		})
	}

	wg.Wait()

	if temp() != "2" {
		t.Error("DoShared2 error")
	}

	t.Log(time.Since(start))
}

func TestDoShared2Chan(t *testing.T) {
	start := time.Now()
	runTime := 0
	temp := func() string {
		ch := wtype.DoSharedChan2(func() (string, error) {
			runTime++
			time.Sleep(time.Second)
			return strconv.Itoa(runTime), nil
		})

		result := <-ch

		return result.Val
	}

	var wg sync.WaitGroup

	for range 10 {
		wg.Go(func() {
			if temp() != "1" {
				t.Error("DoShared2 error")
			}
		})
	}

	wg.Wait()

	if temp() != "2" {
		t.Error("DoShared2 error")
	}

	t.Log(time.Since(start))
}

func TestStringToByte(t *testing.T) {
	s := "Hello World"
	b := []byte(s)

	cb := wtype.StringToByte(s)
	if len(b) != len(cb) {
		t.Fatal("StringToByte error")
	}

	for i, b2 := range cb {
		if b[i] != b2 {
			t.Fatal("StringToByte error")
		}
	}
}

func TestByteToString(t *testing.T) {
	s := "Hello World"
	b := []byte(s)
	bs := wtype.ByteToString(b)
	if s != bs {
		t.Fatal("ByteToString error")
	}
}

func TestAssertion(t *testing.T) {
	toAny := func(a any) any {
		return a
	}
	str := toAny("Hello World")
	num := toAny(3.14)

	if s, ok := wtype.Assert[string](str); !ok || s != "Hello World" {
		t.Error("string Assert error")
	}

	if f, ok := wtype.Assert[float64](num); !ok || f != 3.14 {
		t.Error("float64 Assert error")
	}
}

func TestMapConvert(t *testing.T) {
	m := map[string]int{
		"a": 1,
		"b": 2,
		"c": 3,
	}

	m2 := wtype.MapConvert(m, func(k string, v int) (int, string, bool) {
		return v, k, true
	})

	if len(m2) != 3 {
		t.Error("MapConvert error: len")
	}

	if m2[1] != "a" || m2[2] != "b" || m2[3] != "c" {
		t.Error("MapConvert error: value")
	}

	m3 := wtype.MapConvert(m, func(k string, v int) (int, string, bool) {
		if v%2 == 0 {
			return 0, "", false
		}
		return v, k, true
	})

	if len(m3) != 2 {
		t.Error("MapConvert error: filter len")
	}

	if _, ok := m3[2]; ok {
		t.Error("MapConvert error: filter value")
	}
}

func TestMapReverse(t *testing.T) {
	m := map[string]int{
		"a": 1,
		"b": 2,
		"c": 3,
	}

	m2 := wtype.MapReverse(m)

	if len(m2) != 3 {
		t.Error("MapReverse error: len")
	}

	if m2[1] != "a" || m2[2] != "b" || m2[3] != "c" {
		t.Error("MapReverse error: value")
	}
}

func TestContextIsTimeout(t *testing.T) {
	if wtype.ContextIsTimeout(context.TODO()) {
		t.Error("ContextIsTimeout error: nil")
	}

	if wtype.ContextIsTimeout(context.Background()) {
		t.Error("ContextIsTimeout error: background")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	if wtype.ContextIsTimeout(ctx) {
		t.Error("ContextIsTimeout error: not timeout")
	}

	time.Sleep(20 * time.Millisecond)

	if !wtype.ContextIsTimeout(ctx) {
		t.Error("ContextIsTimeout error: timeout")
	}
}

func TestSliceGroupByKey(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	m := wtype.SliceGroupByKey(s, func(v int) int {
		return v % 2
	})

	if !slices.Equal(m[0], []int{2, 4}) || !slices.Equal(m[1], []int{1, 3, 5}) {
		t.Error("SliceGroupByKey error")
	}
}
