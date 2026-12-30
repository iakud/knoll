package kdsync

import (
	"cmp"
	"iter"
	"slices"
	"time"

	"github.com/iakud/knoll/kdsync/kdsjson"
	"github.com/iakud/knoll/kdsync/wire"
)

type Repeated[T any] interface {
	Len() int
	Clear()
	Get(i int) T
	Set(i int, v T)
	Append(v ...T)
	Index(v T) int
	IndexFunc(f func(T) bool) int
	Contains(v T) bool
	ContainsFunc(f func(T) bool) bool
	Insert(i int, v ...T)
	Delete(i, j int)
	DeleteFunc(del func(T) bool)
	Replace(i, j int, v ...T)
	Reverse()
	All() iter.Seq2[int, T]
	Backward() iter.Seq2[int, T]
	Values() iter.Seq[T]

	ClearDirty()
	ClearPersistDirty()
	Marshal(b []byte) ([]byte, error)
	MarshalChange(b []byte) ([]byte, error)
	MarshalPersistChange(b []byte) ([]byte, error)
	UnmarshalChange(b []byte) error
	WriteJSON(e *kdsjson.Encoder) error
}

// Field repeated check
var _ Repeated[bool] = (*RepeatedField[bool])(nil)
var _ Repeated[int32] = (*RepeatedField[int32])(nil)
var _ Repeated[uint32] = (*RepeatedField[uint32])(nil)
var _ Repeated[int64] = (*RepeatedField[int64])(nil)
var _ Repeated[uint64] = (*RepeatedField[uint64])(nil)
var _ Repeated[float32] = (*RepeatedField[float32])(nil)
var _ Repeated[float64] = (*RepeatedField[float64])(nil)
var _ Repeated[string] = (*RepeatedField[string])(nil)
var _ Repeated[[]byte] = (*RepeatedField[[]byte])(nil)
var _ Repeated[time.Time] = (*RepeatedField[time.Time])(nil)
var _ Repeated[time.Duration] = (*RepeatedField[time.Duration])(nil)
var _ Repeated[struct{}] = (*RepeatedField[struct{}])(nil)

// Field repeated
type RepeatedField[E any] struct {
	data []E

	dirty        bool
	persistDirty bool
	dirtyParent  DirtyFunc

	fieldCodec FieldCodec[E]
}

func (x *RepeatedField[E]) Init(dirtyParent DirtyFunc, fieldCodec FieldCodec[E]) {
	x.dirtyParent = dirtyParent
	x.fieldCodec = fieldCodec
}

func (x *RepeatedField[E]) Len() int {
	return len(x.data)
}

func (x *RepeatedField[E]) Clear() {
	if len(x.data) == 0 {
		return
	}
	clear(x.data)
	x.data = x.data[:0]
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedField[E]) Get(i int) E {
	return x.data[i]
}

func (x *RepeatedField[E]) Set(i int, v E) {
	if x.fieldCodec.Compare(v, x.data[i]) == 0 {
		return
	}
	x.data[i] = v
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedField[E]) Append(v ...E) {
	if len(v) == 0 {
		return
	}
	x.data = append(x.data, v...)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedField[E]) Index(v E) int {
	for i := range x.data {
		if x.fieldCodec.Compare(v, x.data[i]) == 0 {
			return i
		}
	}
	return -1
}

func (x *RepeatedField[E]) IndexFunc(f func(E) bool) int {
	for i := range x.data {
		if f(x.data[i]) {
			return i
		}
	}
	return -1
}

func (x *RepeatedField[E]) Contains(v E) bool {
	return x.Index(v) >= 0
}

func (x *RepeatedField[E]) ContainsFunc(f func(E) bool) bool {
	return x.IndexFunc(f) >= 0
}

func (x *RepeatedField[E]) Insert(i int, v ...E) {
	_ = x.data[i:] // bounds check
	if len(v) == 0 {
		return
	}
	x.data = slices.Insert(x.data, i, v...)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedField[E]) Delete(i, j int) {
	_ = x.data[i:j:len(x.data)] // bounds check
	if i == j {
		return
	}
	x.data = slices.Delete(x.data, i, j)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedField[E]) DeleteFunc(del func(E) bool) {
	i := x.IndexFunc(del)
	if i == -1 {
		return
	}
	for j := i + 1; j < len(x.data); j++ {
		v := x.data[j]
		if del(v) {
			continue
		}
		x.data[i] = v
		i++
	}
	clear(x.data[i:])
	x.data = x.data[:i]
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedField[E]) Replace(i, j int, v ...E) {
	_ = x.data[i:j] // bounds check
	if i == j && len(v) == 0 {
		return
	}
	x.data = slices.Replace(x.data, i, j, v...)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedField[E]) Reverse() {
	if len(x.data) < 2 {
		return
	}
	slices.Reverse(x.data)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedField[E]) All() iter.Seq2[int, E] {
	return slices.All(x.data)
}

func (x *RepeatedField[E]) Backward() iter.Seq2[int, E] {
	return slices.Backward(x.data)
}

func (x *RepeatedField[E]) Values() iter.Seq[E] {
	return slices.Values(x.data)
}

func (x *RepeatedField[E]) updateDirty(t DirtyType) {
	switch t {
	case DirtyType_Sync:
		if x.dirty {
			return
		}
		x.dirty = true
		x.dirtyParent.Invoke(DirtyType_Sync)
	case DirtyType_Persist:
		if x.persistDirty {
			return
		}
		x.persistDirty = true
		x.dirtyParent.Invoke(DirtyType_Persist)
	case DirtyType_SyncAndPersist:
		if x.dirty && x.persistDirty {
			return
		}
		x.dirty = true
		x.persistDirty = true
		x.dirtyParent.Invoke(DirtyType_SyncAndPersist)
	}
}

func (x *RepeatedField[E]) ClearDirty() {
	if !x.dirty {
		return
	}
	x.dirty = false
}

func (x *RepeatedField[E]) ClearPersistDirty() {
	if !x.persistDirty {
		return
	}
	x.persistDirty = false
}

func (x *RepeatedField[E]) Marshal(b []byte) ([]byte, error) {
	if len(x.data) == 0 {
		return b, nil
	}
	for _, v := range x.data {
		b = x.fieldCodec.Marshal(b, v)
	}
	return b, nil
}

func (x *RepeatedField[E]) MarshalChange(b []byte) ([]byte, error) {
	return x.Marshal(b)
}

func (x *RepeatedField[E]) MarshalPersistChange(b []byte) ([]byte, error) {
	return x.Marshal(b)
}

func (x *RepeatedField[E]) UnmarshalChange(b []byte) error {
	var data []E
	for len(b) > 0 {
		v, n, err := x.fieldCodec.Unmarshal(b)
		if err != nil {
			return err
		}
		b = b[n:]
		data = append(data, v)
	}
	x.Clear()
	x.Append(data...)
	return nil
}

func (x *RepeatedField[E]) WriteJSON(e *kdsjson.Encoder) error {
	valueWriter := kdsjson.ValueWriter[E]()
	e.WriteStartArray()
	for _, v := range x.data {
		if err := valueWriter(e, v); err != nil {
			return err
		}
	}
	e.WriteEndArray()
	return nil
}

// Enum repeated
type RepeatedEnum[E ~int32] struct {
	data []E

	dirty        bool
	persistDirty bool
	dirtyParent  DirtyFunc
}

func (x *RepeatedEnum[E]) Init(dirtyParent DirtyFunc) {
	x.dirtyParent = dirtyParent
}

func (x *RepeatedEnum[E]) Len() int {
	return len(x.data)
}

func (x *RepeatedEnum[E]) Clear() {
	if len(x.data) == 0 {
		return
	}
	clear(x.data)
	x.data = x.data[:0]
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedEnum[E]) Get(i int) E {
	return x.data[i]
}

func (x *RepeatedEnum[E]) Set(i int, v E) {
	if cmp.Compare(v, x.data[i]) == 0 {
		return
	}
	x.data[i] = v
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedEnum[E]) Append(v ...E) {
	if len(v) == 0 {
		return
	}
	x.data = append(x.data, v...)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedEnum[E]) Index(v E) int {
	for i := range x.data {
		if cmp.Compare(v, x.data[i]) == 0 {
			return i
		}
	}
	return -1
}

func (x *RepeatedEnum[E]) IndexFunc(f func(E) bool) int {
	for i := range x.data {
		if f(x.data[i]) {
			return i
		}
	}
	return -1
}

func (x *RepeatedEnum[E]) Contains(v E) bool {
	return x.Index(v) >= 0
}

func (x *RepeatedEnum[E]) ContainsFunc(f func(E) bool) bool {
	return x.IndexFunc(f) >= 0
}

func (x *RepeatedEnum[E]) Insert(i int, v ...E) {
	_ = x.data[i:] // bounds check
	if len(v) == 0 {
		return
	}
	x.data = slices.Insert(x.data, i, v...)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedEnum[E]) Delete(i, j int) {
	_ = x.data[i:j:len(x.data)] // bounds check
	if i == j {
		return
	}
	x.data = slices.Delete(x.data, i, j)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedEnum[E]) DeleteFunc(del func(E) bool) {
	i := x.IndexFunc(del)
	if i == -1 {
		return
	}
	for j := i + 1; j < len(x.data); j++ {
		v := x.data[j]
		if del(v) {
			continue
		}
		x.data[i] = v
		i++
	}
	clear(x.data[i:])
	x.data = x.data[:i]
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedEnum[E]) Replace(i, j int, v ...E) {
	_ = x.data[i:j] // bounds check
	if i == j && len(v) == 0 {
		return
	}
	x.data = slices.Replace(x.data, i, j, v...)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedEnum[E]) Reverse() {
	if len(x.data) < 2 {
		return
	}
	slices.Reverse(x.data)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedEnum[E]) All() iter.Seq2[int, E] {
	return slices.All(x.data)
}

func (x *RepeatedEnum[E]) Backward() iter.Seq2[int, E] {
	return slices.Backward(x.data)
}

func (x *RepeatedEnum[E]) Values() iter.Seq[E] {
	return slices.Values(x.data)
}

func (x *RepeatedEnum[E]) updateDirty(t DirtyType) {
	switch t {
	case DirtyType_Sync:
		if x.dirty {
			return
		}
		x.dirty = true
		x.dirtyParent.Invoke(DirtyType_Sync)
	case DirtyType_Persist:
		if x.persistDirty {
			return
		}
		x.persistDirty = true
		x.dirtyParent.Invoke(DirtyType_Persist)
	case DirtyType_SyncAndPersist:
		if x.dirty && x.persistDirty {
			return
		}
		x.dirty = true
		x.persistDirty = true
		x.dirtyParent.Invoke(DirtyType_SyncAndPersist)
	}
}

func (x *RepeatedEnum[E]) ClearDirty() {
	if !x.dirty {
		return
	}
	x.dirty = false
}

func (x *RepeatedEnum[E]) ClearPersistDirty() {
	if !x.persistDirty {
		return
	}
	x.persistDirty = false
}

func (x *RepeatedEnum[E]) Marshal(b []byte) ([]byte, error) {
	if len(x.data) == 0 {
		return b, nil
	}
	for _, v := range x.data {
		b = wire.AppendEnum(b, v)
	}
	return b, nil
}

func (x *RepeatedEnum[E]) MarshalChange(b []byte) ([]byte, error) {
	return x.Marshal(b)
}

func (x *RepeatedEnum[E]) MarshalPersistChange(b []byte) ([]byte, error) {
	return x.Marshal(b)
}

func (x *RepeatedEnum[E]) UnmarshalChange(b []byte) error {
	var data []E
	for len(b) > 0 {
		v, n, err := wire.ConsumeEnum[E](b)
		if err != nil {
			return err
		}
		b = b[n:]
		data = append(data, v)
	}
	x.Clear()
	x.Append(data...)
	return nil
}

func (x *RepeatedEnum[E]) WriteJSON(e *kdsjson.Encoder) error {
	e.WriteStartArray()
	for _, v := range x.data {
		kdsjson.WriteEnumValue(e, v)
	}
	e.WriteEndArray()
	return nil
}

// Message repeated
type RepeatedMessage[T any, E Message[T]] struct {
	data []E

	dirty        bool
	persistDirty bool
	dirtyParent  DirtyFunc

	fieldType *MessageType[T, E]
}

func (x *RepeatedMessage[T, E]) Init(dirtyParent DirtyFunc, fieldType *MessageType[T, E]) {
	x.dirtyParent = dirtyParent
	x.fieldType = fieldType
}

func (x *RepeatedMessage[T, E]) Len() int {
	return len(x.data)
}

func (x *RepeatedMessage[T, E]) Clear() {
	if len(x.data) == 0 {
		return
	}
	for _, v := range x.data {
		x.fieldType.ClearDirtyParent(v)
	}
	clear(x.data)
	x.data = x.data[:0]
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedMessage[T, E]) Get(i int) E {
	return x.data[i]
}

func (x *RepeatedMessage[T, E]) Set(i int, v E) {
	if v == nil {
		panic("the component should not be nil")
	}
	if v == x.data[i] {
		return
	}
	if x.fieldType.CheckDirtyParent(v) {
		panic("the component should be removed from its original place first")
	}
	x.fieldType.SetDirtyParent(v, x.updateDirty)
	x.fieldType.ClearDirtyParent(x.data[i])
	x.data[i] = v
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedMessage[T, E]) Append(v ...E) {
	if len(v) == 0 {
		return
	}
	for i := range v {
		if v[i] == nil {
			panic("the component should not be nil")
		}
		if x.fieldType.CheckDirtyParent(v[i]) {
			panic("the component should be removed from its original place first")
		}
	}
	for i := range v {
		x.fieldType.SetDirtyParent(v[i], x.updateDirty)
	}
	x.data = append(x.data, v...)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedMessage[T, E]) Index(v E) int {
	for i := range x.data {
		if x.data[i] == v {
			return i
		}
	}
	return -1
}

func (x *RepeatedMessage[T, E]) IndexFunc(f func(E) bool) int {
	for i := range x.data {
		if f(x.data[i]) {
			return i
		}
	}
	return -1
}

func (x *RepeatedMessage[T, E]) Contains(v E) bool {
	return x.Index(v) >= 0
}

func (x *RepeatedMessage[T, E]) ContainsFunc(f func(E) bool) bool {
	return x.IndexFunc(f) >= 0
}

func (x *RepeatedMessage[T, E]) Insert(i int, v ...E) {
	_ = x.data[i:] // bounds check
	if len(v) == 0 {
		return
	}
	for j := range v {
		if v[j] == nil {
			panic("the component should not be nil")
		}
		if x.fieldType.CheckDirtyParent(v[j]) {
			panic("the component should be removed from its original place first")
		}
	}
	for j := range v {
		x.fieldType.SetDirtyParent(v[j], x.updateDirty)
	}
	x.data = slices.Insert(x.data, i, v...)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedMessage[T, E]) Delete(i, j int) {
	if i == j {
		return
	}
	r := x.data[i:j:len(x.data)]
	for k := range r {
		x.fieldType.ClearDirtyParent(r[k])
	}
	x.data = slices.Delete(x.data, i, j)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedMessage[T, E]) DeleteFunc(del func(E) bool) {
	i := x.IndexFunc(del)
	if i == -1 {
		return
	}
	x.fieldType.ClearDirtyParent(x.data[i])
	for j := i + 1; j < len(x.data); j++ {
		v := x.data[j]
		if del(v) {
			x.fieldType.ClearDirtyParent(v)
			continue
		}
		x.data[i] = v
		i++
	}
	clear(x.data[i:])
	x.data = x.data[:i]
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedMessage[T, E]) Replace(i, j int, v ...E) {
	if i == j && len(v) == 0 {
		return
	}
	for k := range v {
		if v[k] == nil {
			panic("the component should not be nil")
		}
		if x.fieldType.CheckDirtyParent(v[k]) {
			panic("the component should be removed from its original place first")
		}
	}
	for k := range v {
		x.fieldType.SetDirtyParent(v[k], x.updateDirty)
	}
	r := x.data[i:j:len(x.data)]
	for k := range r {
		x.fieldType.ClearDirtyParent(r[k])
	}
	x.data = slices.Replace(x.data, i, j, v...)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedMessage[T, E]) Reverse() {
	if len(x.data) < 2 {
		return
	}
	slices.Reverse(x.data)
	x.updateDirty(DirtyType_SyncAndPersist)
}

func (x *RepeatedMessage[T, E]) All() iter.Seq2[int, E] {
	return slices.All(x.data)
}

func (x *RepeatedMessage[T, E]) Backward() iter.Seq2[int, E] {
	return slices.Backward(x.data)
}

func (x *RepeatedMessage[T, E]) Values() iter.Seq[E] {
	return slices.Values(x.data)
}

func (x *RepeatedMessage[T, E]) updateDirty(t DirtyType) {
	switch t {
	case DirtyType_Sync:
		if x.dirty {
			return
		}
		x.dirty = true
		x.dirtyParent.Invoke(DirtyType_Sync)
	case DirtyType_Persist:
		if x.persistDirty {
			return
		}
		x.persistDirty = true
		x.dirtyParent.Invoke(DirtyType_Persist)
	case DirtyType_SyncAndPersist:
		if x.dirty && x.persistDirty {
			return
		}
		x.dirty = true
		x.persistDirty = true
		x.dirtyParent.Invoke(DirtyType_SyncAndPersist)
	}
}

func (x *RepeatedMessage[T, E]) ClearDirty() {
	if !x.dirty {
		return
	}
	for _, v := range x.data {
		v.ClearDirty()
	}
	x.dirty = false
}

func (x *RepeatedMessage[T, E]) ClearPersistDirty() {
	if !x.persistDirty {
		return
	}
	for _, v := range x.data {
		v.ClearPersistDirty()
	}
	x.persistDirty = false
}

func (x *RepeatedMessage[T, E]) Marshal(b []byte) ([]byte, error) {
	if len(x.data) == 0 {
		return b, nil
	}
	for _, v := range x.data {
		var err error
		if b, err = wire.AppendMessage(b, v); err != nil {
			return b, err
		}
	}
	return b, nil
}

func (x *RepeatedMessage[T, E]) MarshalChange(b []byte) ([]byte, error) {
	return x.Marshal(b)
}

func (x *RepeatedMessage[T, E]) MarshalPersistChange(b []byte) ([]byte, error) {
	return x.Marshal(b)
}

func (x *RepeatedMessage[T, E]) UnmarshalChange(b []byte) error {
	var data []E
	for len(b) > 0 {
		var v E = x.fieldType.New()
		n, err := wire.ConsumeMessage(b, v)
		if err != nil {
			return err
		}
		b = b[n:]
		data = append(data, v)
	}
	x.Clear()
	x.Append(data...)
	return nil
}

func (x *RepeatedMessage[T, E]) WriteJSON(e *kdsjson.Encoder) error {
	e.WriteStartArray()
	for _, v := range x.data {
		if err := e.WriteValue(v); err != nil {
			return err
		}
	}
	e.WriteEndArray()
	return nil
}
