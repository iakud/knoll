package kdsync

import (
	"cmp"
	"iter"
	"maps"
	"slices"
	"time"

	"github.com/iakud/knoll/kdsync/kdsjson"
	"github.com/iakud/knoll/kdsync/wire"
)

type Map[K comparable, V any] interface {
	Len() int
	Clear()
	Get(k K) (V, bool)
	Set(k K, v V)
	Delete(k K)
	All() iter.Seq2[K, V]
	Keys() iter.Seq[K]
	Values() iter.Seq[V]

	ClearDirty()
	ClearPersistDirty()
	Marshal(b []byte) ([]byte, error)
	MarshalChange(b []byte) ([]byte, error)
	MarshalPersistChange(b []byte) ([]byte, error)
	UnmarshalChange(b []byte) error
	WriteJSON(e *kdsjson.Encoder) error
}

// Field map check
var _ Map[bool, bool] = (*MapField[bool, bool])(nil)
var _ Map[int32, int32] = (*MapField[int32, int32])(nil)
var _ Map[uint32, uint32] = (*MapField[uint32, uint32])(nil)
var _ Map[int64, int64] = (*MapField[int64, int64])(nil)
var _ Map[uint64, uint64] = (*MapField[uint64, uint64])(nil)
var _ Map[float32, float32] = (*MapField[float32, float32])(nil)
var _ Map[float64, float64] = (*MapField[float64, float64])(nil)
var _ Map[string, string] = (*MapField[string, string])(nil)
var _ Map[string, []byte] = (*MapField[string, []byte])(nil)
var _ Map[string, time.Time] = (*MapField[string, time.Time])(nil)
var _ Map[string, time.Duration] = (*MapField[string, time.Duration])(nil)

// Field map
type MapField[K comparable, V any] struct {
	data map[K]V

	cleared bool
	updated map[K]struct{}
	deleted map[K]struct{}

	persistCleared bool
	persistUpdated map[K]struct{}
	persistDeleted map[K]struct{}

	dirtyParent DirtyFunc

	keyCodec   FieldCodec[K]
	valueCodec FieldCodec[V]
}

func (x *MapField[K, V]) Init(dirtyParent DirtyFunc, keyCodec FieldCodec[K], valueCodec FieldCodec[V]) {
	x.data = make(map[K]V)
	x.updated = make(map[K]struct{})
	x.deleted = make(map[K]struct{})
	x.persistUpdated = make(map[K]struct{})
	x.persistDeleted = make(map[K]struct{})
	x.dirtyParent = dirtyParent
	x.keyCodec = keyCodec
	x.valueCodec = valueCodec
}

func (x *MapField[K, V]) Len() int {
	return len(x.data)
}

func (x *MapField[K, V]) Clear() {
	if len(x.data) == 0 {
		return
	}
	clear(x.data)
	x.updateDirtyCleared(DirtyType_SyncAndPersist)
}

func (x *MapField[K, V]) Get(k K) (V, bool) {
	v, ok := x.data[k]
	return v, ok
}

func (x *MapField[K, V]) Set(k K, v V) {
	if e, ok := x.data[k]; ok {
		if x.valueCodec.Compare(v, e) == 0 {
			return
		}
	}
	x.data[k] = v
	x.updateDirtyUpdated(k, DirtyType_SyncAndPersist)
}

func (x *MapField[K, V]) Delete(k K) {
	if _, ok := x.data[k]; !ok {
		return
	}
	delete(x.data, k)
	x.updateDirtyDeleted(k, DirtyType_SyncAndPersist)
}

func (x *MapField[K, V]) All() iter.Seq2[K, V] {
	return maps.All(x.data)
}

func (x *MapField[K, V]) Keys() iter.Seq[K] {
	return maps.Keys(x.data)
}

func (x *MapField[K, V]) Values() iter.Seq[V] {
	return maps.Values(x.data)
}

func (x *MapField[K, V]) updateDirtyCleared(t DirtyType) {
	switch t {
	case DirtyType_Sync:
		if x.cleared && len(x.updated) == 0 && len(x.deleted) == 0 {
			return
		}
		x.cleared = true
		clear(x.updated)
		clear(x.deleted)
		x.dirtyParent.Invoke(DirtyType_Sync)
	case DirtyType_Persist:
		if x.persistCleared && len(x.persistUpdated) == 0 && len(x.persistDeleted) == 0 {
			return
		}
		x.persistCleared = true
		clear(x.persistUpdated)
		clear(x.persistDeleted)
		x.dirtyParent.Invoke(DirtyType_Persist)
	case DirtyType_SyncAndPersist:
		if x.cleared && x.persistCleared && len(x.updated) == 0 && len(x.deleted) == 0 && len(x.persistUpdated) == 0 && len(x.persistDeleted) == 0 {
			return
		}
		x.cleared = true
		clear(x.updated)
		clear(x.deleted)
		x.persistCleared = true
		clear(x.persistUpdated)
		clear(x.persistDeleted)
		x.dirtyParent.Invoke(DirtyType_SyncAndPersist)
	}
}

func (x *MapField[K, V]) updateDirtyUpdated(k K, t DirtyType) {
	switch t {
	case DirtyType_Sync:
		if _, ok := x.updated[k]; ok {
			return
		}
		x.updated[k] = struct{}{}
		delete(x.deleted, k)
		x.dirtyParent.Invoke(DirtyType_Sync)
	case DirtyType_Persist:
		if _, persistOk := x.persistUpdated[k]; persistOk {
			return
		}
		x.persistUpdated[k] = struct{}{}
		delete(x.persistDeleted, k)
		x.dirtyParent.Invoke(DirtyType_Persist)
	case DirtyType_SyncAndPersist:
		_, ok := x.updated[k]
		_, persistOk := x.persistUpdated[k]
		if ok && persistOk {
			return
		}
		x.updated[k] = struct{}{}
		delete(x.deleted, k)
		x.persistUpdated[k] = struct{}{}
		delete(x.persistDeleted, k)
		x.dirtyParent.Invoke(DirtyType_SyncAndPersist)
	}
}

func (x *MapField[K, V]) updateDirtyDeleted(k K, t DirtyType) {
	switch t {
	case DirtyType_Sync:
		if _, ok := x.deleted[k]; ok {
			return
		}
		delete(x.updated, k)
		x.deleted[k] = struct{}{}
		x.dirtyParent.Invoke(DirtyType_Sync)
	case DirtyType_Persist:
		if _, persistOk := x.persistDeleted[k]; persistOk {
			return
		}
		delete(x.persistUpdated, k)
		x.persistDeleted[k] = struct{}{}
		x.dirtyParent.Invoke(DirtyType_Persist)
	case DirtyType_SyncAndPersist:
		_, ok := x.deleted[k]
		_, persistOk := x.persistDeleted[k]
		if ok && persistOk {
			return
		}
		delete(x.updated, k)
		x.deleted[k] = struct{}{}
		delete(x.persistUpdated, k)
		x.persistDeleted[k] = struct{}{}
		x.dirtyParent.Invoke(DirtyType_SyncAndPersist)
	}
}

func (x *MapField[K, V]) ClearDirty() {
	if !x.cleared && len(x.updated) == 0 && len(x.deleted) == 0 {
		return
	}
	x.cleared = false
	clear(x.updated)
	clear(x.deleted)
}

func (x *MapField[K, V]) ClearPersistDirty() {
	if !x.persistCleared && len(x.persistUpdated) == 0 && len(x.persistDeleted) == 0 {
		return
	}
	x.persistCleared = false
	clear(x.persistUpdated)
	clear(x.persistDeleted)
}

func (x *MapField[K, V]) Marshal(b []byte) ([]byte, error) {
	var pos int
	var err error
	if b, err = wire.MarshalBool(b, wire.MapClearFieldNumber, true); err != nil {
		return b, err
	}
	for k, v := range x.data {
		b = wire.AppendTag(b, wire.MapEntryFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		b = wire.AppendTag(b, wire.MapEntryKeyFieldNumber, x.keyCodec.WireType())
		b = x.keyCodec.Marshal(b, k)
		b = wire.AppendTag(b, wire.MapEntryValueFieldNumber, x.valueCodec.WireType())
		b = x.valueCodec.Marshal(b, v)
		b = wire.FinishSpeculativeLength(b, pos)
	}
	return b, err
}

func (x *MapField[K, V]) MarshalChange(b []byte) ([]byte, error) {
	var pos int
	var err error
	if x.cleared {
		if b, err = wire.MarshalBool(b, wire.MapClearFieldNumber, true); err != nil {
			return b, err
		}
	}
	if len(x.deleted) > 0 {
		b = wire.AppendTag(b, wire.MapDeleteFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		for k := range x.deleted {
			b = x.keyCodec.Marshal(b, k)
		}
		b = wire.FinishSpeculativeLength(b, pos)
	}
	for k := range x.updated {
		v, ok := x.data[k]
		if !ok {
			continue
		}
		b = wire.AppendTag(b, wire.MapEntryFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		b = wire.AppendTag(b, wire.MapEntryKeyFieldNumber, x.keyCodec.WireType())
		b = x.keyCodec.Marshal(b, k)
		b = wire.AppendTag(b, wire.MapEntryValueFieldNumber, x.valueCodec.WireType())
		b = x.valueCodec.Marshal(b, v)
		b = wire.FinishSpeculativeLength(b, pos)
	}
	return b, err
}

func (x *MapField[K, V]) MarshalPersistChange(b []byte) ([]byte, error) {
	var pos int
	var err error
	if x.persistCleared {
		if b, err = wire.MarshalBool(b, wire.MapClearFieldNumber, true); err != nil {
			return b, err
		}
	}
	if len(x.persistDeleted) > 0 {
		b = wire.AppendTag(b, wire.MapDeleteFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		for k := range x.persistDeleted {
			b = x.keyCodec.Marshal(b, k)
		}
		b = wire.FinishSpeculativeLength(b, pos)
	}
	for k := range x.persistUpdated {
		v, ok := x.data[k]
		if !ok {
			continue
		}
		b = wire.AppendTag(b, wire.MapEntryFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		b = wire.AppendTag(b, wire.MapEntryKeyFieldNumber, x.keyCodec.WireType())
		b = x.keyCodec.Marshal(b, k)
		b = wire.AppendTag(b, wire.MapEntryValueFieldNumber, x.valueCodec.WireType())
		b = x.valueCodec.Marshal(b, v)
		b = wire.FinishSpeculativeLength(b, pos)
	}
	return b, err
}

func (x *MapField[K, V]) UnmarshalChange(b []byte) error {
	var cleared bool
	var deleted []byte
	var updated [][]byte
	for len(b) > 0 {
		num, wtyp, tagLen, err := wire.ConsumeTag(b)
		if err != nil {
			return err
		}
		var valLen int
		err = wire.ErrUnknown
		switch num {
		case wire.MapClearFieldNumber:
			cleared, valLen, err = wire.UnmarshalBool(b[tagLen:], wtyp)
		case wire.MapDeleteFieldNumber:
			deleted, valLen, err = wire.UnmarshalBytes(b[tagLen:], wtyp)
		case wire.MapEntryFieldNumber:
			var entry []byte
			if entry, valLen, err = wire.UnmarshalBytes(b[tagLen:], wtyp); err != nil {
				break
			}
			updated = append(updated, entry)
		}
		if err == wire.ErrUnknown {
			if valLen, err = wire.ConsumeFieldValue(num, wtyp, b[tagLen:]); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		b = b[tagLen+valLen:]
	}
	if cleared {
		x.Clear()
	}
	for b := deleted; len(b) > 0; {
		k, n, err := x.keyCodec.Unmarshal(b)
		if err != nil {
			return err
		}
		b = b[n:]
		x.Delete(k)
	}
	for _, b := range updated {
		var k K
		var v V
		for len(b) > 0 {
			num, wtyp, tagLen, err := wire.ConsumeTag(b)
			if err != nil {
				return err
			}
			var valLen int
			err = wire.ErrUnknown
			switch num {
			case wire.MapEntryKeyFieldNumber:
				if wtyp != x.keyCodec.WireType() {
					break
				}
				k, valLen, err = x.keyCodec.Unmarshal(b[tagLen:])
			case wire.MapEntryValueFieldNumber:
				if wtyp != x.valueCodec.WireType() {
					break
				}
				v, valLen, err = x.valueCodec.Unmarshal(b[tagLen:])
			}
			if err == wire.ErrUnknown {
				if valLen, err = wire.ConsumeFieldValue(num, wtyp, b[tagLen:]); err != nil {
					return err
				}
			} else if err != nil {
				return err
			}
			b = b[tagLen+valLen:]
		}
		x.Set(k, v)
	}
	return nil
}

func (x *MapField[K, V]) WriteJSON(e *kdsjson.Encoder) error {
	nameWriter := kdsjson.NameWriter[K]()
	valueWriter := kdsjson.ValueWriter[V]()
	e.WriteStartObject()
	keys := slices.SortedFunc(maps.Keys(x.data), x.keyCodec.Compare)
	for _, k := range keys {
		if err := nameWriter(e, k); err != nil {
			return err
		}
		if err := valueWriter(e, x.data[k]); err != nil {
			return err
		}
	}
	e.WriteEndObject()
	return nil
}

// Enum map
type MapEnum[K comparable, V ~int32] struct {
	data map[K]V

	cleared bool
	updated map[K]struct{}
	deleted map[K]struct{}

	persistCleared bool
	persistUpdated map[K]struct{}
	persistDeleted map[K]struct{}

	dirtyParent DirtyFunc

	keyCodec FieldCodec[K]
}

func (x *MapEnum[K, V]) Init(dirtyParent DirtyFunc, keyCodec FieldCodec[K]) {
	x.data = make(map[K]V)
	x.updated = make(map[K]struct{})
	x.deleted = make(map[K]struct{})
	x.persistUpdated = make(map[K]struct{})
	x.persistDeleted = make(map[K]struct{})
	x.dirtyParent = dirtyParent
	x.keyCodec = keyCodec
}

func (x *MapEnum[K, V]) Len() int {
	return len(x.data)
}

func (x *MapEnum[K, V]) Clear() {
	if len(x.data) == 0 {
		return
	}
	clear(x.data)
	x.updateDirtyCleared(DirtyType_SyncAndPersist)
}

func (x *MapEnum[K, V]) Get(k K) (V, bool) {
	v, ok := x.data[k]
	return v, ok
}

func (x *MapEnum[K, V]) Set(k K, v V) {
	if e, ok := x.data[k]; ok {
		if cmp.Compare(v, e) == 0 {
			return
		}
	}
	x.data[k] = v
	x.updateDirtyUpdated(k, DirtyType_SyncAndPersist)
}

func (x *MapEnum[K, V]) Delete(k K) {
	if _, ok := x.data[k]; !ok {
		return
	}
	delete(x.data, k)
	x.updateDirtyDeleted(k, DirtyType_SyncAndPersist)
}

func (x *MapEnum[K, V]) All() iter.Seq2[K, V] {
	return maps.All(x.data)
}

func (x *MapEnum[K, V]) Keys() iter.Seq[K] {
	return maps.Keys(x.data)
}

func (x *MapEnum[K, V]) Values() iter.Seq[V] {
	return maps.Values(x.data)
}

func (x *MapEnum[K, V]) updateDirtyCleared(t DirtyType) {
	switch t {
	case DirtyType_Sync:
		if x.cleared && len(x.updated) == 0 && len(x.deleted) == 0 {
			return
		}
		x.cleared = true
		clear(x.updated)
		clear(x.deleted)
		x.dirtyParent.Invoke(DirtyType_Sync)
	case DirtyType_Persist:
		if x.persistCleared && len(x.persistUpdated) == 0 && len(x.persistDeleted) == 0 {
			return
		}
		x.persistCleared = true
		clear(x.persistUpdated)
		clear(x.persistDeleted)
		x.dirtyParent.Invoke(DirtyType_Persist)
	case DirtyType_SyncAndPersist:
		if x.cleared && x.persistCleared && len(x.updated) == 0 && len(x.deleted) == 0 && len(x.persistUpdated) == 0 && len(x.persistDeleted) == 0 {
			return
		}
		x.cleared = true
		clear(x.updated)
		clear(x.deleted)
		x.persistCleared = true
		clear(x.persistUpdated)
		clear(x.persistDeleted)
		x.dirtyParent.Invoke(DirtyType_SyncAndPersist)
	}
}

func (x *MapEnum[K, V]) updateDirtyUpdated(k K, t DirtyType) {
	switch t {
	case DirtyType_Sync:
		if _, ok := x.updated[k]; ok {
			return
		}
		x.updated[k] = struct{}{}
		delete(x.deleted, k)
		x.dirtyParent.Invoke(DirtyType_Sync)
	case DirtyType_Persist:
		if _, persistOk := x.persistUpdated[k]; persistOk {
			return
		}
		x.persistUpdated[k] = struct{}{}
		delete(x.persistDeleted, k)
		x.dirtyParent.Invoke(DirtyType_Persist)
	case DirtyType_SyncAndPersist:
		_, ok := x.updated[k]
		_, persistOk := x.persistUpdated[k]
		if ok && persistOk {
			return
		}
		x.updated[k] = struct{}{}
		delete(x.deleted, k)
		x.persistUpdated[k] = struct{}{}
		delete(x.persistDeleted, k)
		x.dirtyParent.Invoke(DirtyType_SyncAndPersist)
	}
}

func (x *MapEnum[K, V]) updateDirtyDeleted(k K, t DirtyType) {
	switch t {
	case DirtyType_Sync:
		if _, ok := x.deleted[k]; ok {
			return
		}
		delete(x.updated, k)
		x.deleted[k] = struct{}{}
		x.dirtyParent.Invoke(DirtyType_Sync)
	case DirtyType_Persist:
		if _, persistOk := x.persistDeleted[k]; persistOk {
			return
		}
		delete(x.persistUpdated, k)
		x.persistDeleted[k] = struct{}{}
		x.dirtyParent.Invoke(DirtyType_Persist)
	case DirtyType_SyncAndPersist:
		_, ok := x.deleted[k]
		_, persistOk := x.persistDeleted[k]
		if ok && persistOk {
			return
		}
		delete(x.updated, k)
		x.deleted[k] = struct{}{}
		delete(x.persistUpdated, k)
		x.persistDeleted[k] = struct{}{}
		x.dirtyParent.Invoke(DirtyType_SyncAndPersist)
	}
}

func (x *MapEnum[K, V]) ClearDirty() {
	if !x.cleared && len(x.updated) == 0 && len(x.deleted) == 0 {
		return
	}
	x.cleared = false
	clear(x.updated)
	clear(x.deleted)
}

func (x *MapEnum[K, V]) ClearPersistDirty() {
	if !x.persistCleared && len(x.persistUpdated) == 0 && len(x.persistDeleted) == 0 {
		return
	}
	x.persistCleared = false
	clear(x.persistUpdated)
	clear(x.persistDeleted)
}

func (x *MapEnum[K, V]) Marshal(b []byte) ([]byte, error) {
	var pos int
	var err error
	if b, err = wire.MarshalBool(b, wire.MapClearFieldNumber, true); err != nil {
		return b, err
	}
	for k, v := range x.data {
		b = wire.AppendTag(b, wire.MapEntryFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		b = wire.AppendTag(b, wire.MapEntryKeyFieldNumber, x.keyCodec.WireType())
		b = x.keyCodec.Marshal(b, k)
		b = wire.AppendTag(b, wire.MapEntryValueFieldNumber, wire.VarintType)
		b = wire.AppendEnum(b, v)
		b = wire.FinishSpeculativeLength(b, pos)
	}
	return b, err
}

func (x *MapEnum[K, V]) MarshalChange(b []byte) ([]byte, error) {
	var pos int
	var err error
	if x.cleared {
		if b, err = wire.MarshalBool(b, wire.MapClearFieldNumber, true); err != nil {
			return b, err
		}
	}
	if len(x.deleted) > 0 {
		b = wire.AppendTag(b, wire.MapDeleteFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		for k := range x.deleted {
			b = x.keyCodec.Marshal(b, k)
		}
		b = wire.FinishSpeculativeLength(b, pos)
	}
	for k := range x.updated {
		v, ok := x.data[k]
		if !ok {
			continue
		}
		b = wire.AppendTag(b, wire.MapEntryFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		b = wire.AppendTag(b, wire.MapEntryKeyFieldNumber, x.keyCodec.WireType())
		b = x.keyCodec.Marshal(b, k)
		b = wire.AppendTag(b, wire.MapEntryValueFieldNumber, wire.VarintType)
		b = wire.AppendEnum(b, v)
		b = wire.FinishSpeculativeLength(b, pos)
	}
	return b, err
}

func (x *MapEnum[K, V]) MarshalPersistChange(b []byte) ([]byte, error) {
	var pos int
	var err error
	if x.persistCleared {
		if b, err = wire.MarshalBool(b, wire.MapClearFieldNumber, true); err != nil {
			return b, err
		}
	}
	if len(x.persistDeleted) > 0 {
		b = wire.AppendTag(b, wire.MapDeleteFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		for k := range x.persistDeleted {
			b = x.keyCodec.Marshal(b, k)
		}
		b = wire.FinishSpeculativeLength(b, pos)
	}
	for k := range x.persistUpdated {
		v, ok := x.data[k]
		if !ok {
			continue
		}
		b = wire.AppendTag(b, wire.MapEntryFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		b = wire.AppendTag(b, wire.MapEntryKeyFieldNumber, x.keyCodec.WireType())
		b = x.keyCodec.Marshal(b, k)
		b = wire.AppendTag(b, wire.MapEntryValueFieldNumber, wire.VarintType)
		b = wire.AppendEnum(b, v)
		b = wire.FinishSpeculativeLength(b, pos)
	}
	return b, err
}

func (x *MapEnum[K, V]) UnmarshalChange(b []byte) error {
	var cleared bool
	var deleted []byte
	var updated [][]byte
	for len(b) > 0 {
		num, wtyp, tagLen, err := wire.ConsumeTag(b)
		if err != nil {
			return err
		}
		var valLen int
		err = wire.ErrUnknown
		switch num {
		case wire.MapClearFieldNumber:
			cleared, valLen, err = wire.UnmarshalBool(b[tagLen:], wtyp)
		case wire.MapDeleteFieldNumber:
			deleted, valLen, err = wire.UnmarshalBytes(b[tagLen:], wtyp)
		case wire.MapEntryFieldNumber:
			var entry []byte
			if entry, valLen, err = wire.UnmarshalBytes(b[tagLen:], wtyp); err != nil {
				break
			}
			updated = append(updated, entry)
		}
		if err == wire.ErrUnknown {
			if valLen, err = wire.ConsumeFieldValue(num, wtyp, b[tagLen:]); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		b = b[tagLen+valLen:]
	}
	if cleared {
		x.Clear()
	}
	for b := deleted; len(b) > 0; {
		k, n, err := x.keyCodec.Unmarshal(b)
		if err != nil {
			return err
		}
		b = b[n:]
		x.Delete(k)
	}
	for _, b := range updated {
		var k K
		var v V
		for len(b) > 0 {
			num, wtyp, tagLen, err := wire.ConsumeTag(b)
			if err != nil {
				return err
			}
			var valLen int
			err = wire.ErrUnknown
			switch num {
			case wire.MapEntryKeyFieldNumber:
				if wtyp != x.keyCodec.WireType() {
					break
				}
				k, valLen, err = x.keyCodec.Unmarshal(b[tagLen:])
			case wire.MapEntryValueFieldNumber:
				if wtyp != wire.VarintType {
					break
				}
				v, valLen, err = wire.ConsumeEnum[V](b[tagLen:])
			}
			if err == wire.ErrUnknown {
				if valLen, err = wire.ConsumeFieldValue(num, wtyp, b[tagLen:]); err != nil {
					return err
				}
			} else if err != nil {
				return err
			}
			b = b[tagLen+valLen:]
		}
		x.Set(k, v)
	}
	return nil
}

func (x *MapEnum[K, V]) WriteJSON(e *kdsjson.Encoder) error {
	nameWriter := kdsjson.NameWriter[K]()
	e.WriteStartObject()
	keys := slices.SortedFunc(maps.Keys(x.data), x.keyCodec.Compare)
	for _, k := range keys {
		if err := nameWriter(e, k); err != nil {
			return err
		}
		kdsjson.WriteEnumValue(e, x.data[k])
	}
	e.WriteEndObject()
	return nil
}

// Message map
type MapMessage[K comparable, T any, V Message[T]] struct {
	data map[K]V

	cleared bool
	updated map[K]struct{}
	deleted map[K]struct{}

	persistCleared bool
	persistUpdated map[K]struct{}
	persistDeleted map[K]struct{}

	dirtyParent DirtyFunc

	keyCodec  FieldCodec[K]
	valueType *MessageType[T, V]
}

func (x *MapMessage[K, T, V]) Init(dirtyParent DirtyFunc, keyCodec FieldCodec[K], valueType *MessageType[T, V]) {
	x.data = make(map[K]V)
	x.updated = make(map[K]struct{})
	x.deleted = make(map[K]struct{})
	x.persistUpdated = make(map[K]struct{})
	x.persistDeleted = make(map[K]struct{})
	x.dirtyParent = dirtyParent
	x.keyCodec = keyCodec
	x.valueType = valueType
}

func (x *MapMessage[K, T, V]) Len() int {
	return len(x.data)
}

func (x *MapMessage[K, T, V]) Clear() {
	if len(x.data) == 0 {
		return
	}
	for _, v := range x.data {
		x.valueType.ClearDirtyParent(v)
	}
	clear(x.data)
	x.updateDirtyCleared(DirtyType_SyncAndPersist)
}

func (x *MapMessage[K, T, V]) Get(k K) (V, bool) {
	v, ok := x.data[k]
	return v, ok
}

func (x *MapMessage[K, T, V]) Set(k K, v V) {
	if v == nil {
		panic("the component should not be nil")
	}
	e, ok := x.data[k]
	if ok && e == v {
		return
	}
	if x.valueType.CheckDirtyParent(v) {
		panic("the component should be removed from its original place first")
	}
	if ok {
		x.valueType.ClearDirtyParent(e)
	}
	x.valueType.SetDirtyParent(v, func(t DirtyType) {
		x.updateDirtyUpdated(k, t)
	})
	x.data[k] = v
	x.updateDirtyUpdated(k, DirtyType_SyncAndPersist)
}

func (x *MapMessage[K, T, V]) Delete(k K) {
	v, ok := x.data[k]
	if !ok {
		return
	}
	x.valueType.ClearDirtyParent(v)
	delete(x.data, k)
	x.updateDirtyDeleted(k, DirtyType_SyncAndPersist)
}

func (x *MapMessage[K, T, V]) All() iter.Seq2[K, V] {
	return maps.All(x.data)
}

func (x *MapMessage[K, T, V]) Keys() iter.Seq[K] {
	return maps.Keys(x.data)
}

func (x *MapMessage[K, T, V]) Values() iter.Seq[V] {
	return maps.Values(x.data)
}

func (x *MapMessage[K, T, V]) updateDirtyCleared(t DirtyType) {
	switch t {
	case DirtyType_Sync:
		if x.cleared && len(x.updated) == 0 && len(x.deleted) == 0 {
			return
		}
		x.cleared = true
		clear(x.updated)
		clear(x.deleted)
		x.dirtyParent.Invoke(DirtyType_Sync)
	case DirtyType_Persist:
		if x.persistCleared && len(x.persistUpdated) == 0 && len(x.persistDeleted) == 0 {
			return
		}
		x.persistCleared = true
		clear(x.persistUpdated)
		clear(x.persistDeleted)
		x.dirtyParent.Invoke(DirtyType_Persist)
	case DirtyType_SyncAndPersist:
		if x.cleared && x.persistCleared && len(x.updated) == 0 && len(x.deleted) == 0 && len(x.persistUpdated) == 0 && len(x.persistDeleted) == 0 {
			return
		}
		x.cleared = true
		clear(x.updated)
		clear(x.deleted)
		x.persistCleared = true
		clear(x.persistUpdated)
		clear(x.persistDeleted)
		x.dirtyParent.Invoke(DirtyType_SyncAndPersist)
	}
}

func (x *MapMessage[K, T, V]) updateDirtyUpdated(k K, t DirtyType) {
	switch t {
	case DirtyType_Sync:
		if _, ok := x.updated[k]; ok {
			return
		}
		x.updated[k] = struct{}{}
		delete(x.deleted, k)
		x.dirtyParent.Invoke(DirtyType_Sync)
	case DirtyType_Persist:
		if _, persistOk := x.persistUpdated[k]; persistOk {
			return
		}
		x.persistUpdated[k] = struct{}{}
		delete(x.persistDeleted, k)
		x.dirtyParent.Invoke(DirtyType_Persist)
	case DirtyType_SyncAndPersist:
		_, ok := x.updated[k]
		_, persistOk := x.persistUpdated[k]
		if ok && persistOk {
			return
		}
		x.updated[k] = struct{}{}
		delete(x.deleted, k)
		x.persistUpdated[k] = struct{}{}
		delete(x.persistDeleted, k)
		x.dirtyParent.Invoke(DirtyType_SyncAndPersist)
	}
}

func (x *MapMessage[K, T, V]) updateDirtyDeleted(k K, t DirtyType) {
	switch t {
	case DirtyType_Sync:
		if _, ok := x.deleted[k]; ok {
			return
		}
		delete(x.updated, k)
		x.deleted[k] = struct{}{}
		x.dirtyParent.Invoke(DirtyType_Sync)
	case DirtyType_Persist:
		if _, persistOk := x.persistDeleted[k]; persistOk {
			return
		}
		delete(x.persistUpdated, k)
		x.persistDeleted[k] = struct{}{}
		x.dirtyParent.Invoke(DirtyType_Persist)
	case DirtyType_SyncAndPersist:
		_, ok := x.deleted[k]
		_, persistOk := x.persistDeleted[k]
		if ok && persistOk {
			return
		}
		delete(x.updated, k)
		x.deleted[k] = struct{}{}
		delete(x.persistUpdated, k)
		x.persistDeleted[k] = struct{}{}
		x.dirtyParent.Invoke(DirtyType_SyncAndPersist)
	}
}

func (x *MapMessage[K, T, V]) ClearDirty() {
	if !x.cleared && len(x.updated) == 0 && len(x.deleted) == 0 {
		return
	}
	for k := range x.updated {
		v, ok := x.data[k]
		if !ok {
			continue
		}
		v.ClearDirty()
	}
	x.cleared = false
	clear(x.updated)
	clear(x.deleted)
}

func (x *MapMessage[K, T, V]) ClearPersistDirty() {
	if !x.persistCleared && len(x.persistUpdated) == 0 && len(x.persistDeleted) == 0 {
		return
	}
	for k := range x.persistUpdated {
		v, ok := x.data[k]
		if !ok {
			continue
		}
		v.ClearPersistDirty()
	}
	x.persistCleared = false
	clear(x.persistUpdated)
	clear(x.persistDeleted)
}

func (x *MapMessage[K, T, V]) Marshal(b []byte) ([]byte, error) {
	var pos int
	var err error
	if b, err = wire.MarshalBool(b, wire.MapClearFieldNumber, true); err != nil {
		return b, err
	}
	for k, v := range x.data {
		b = wire.AppendTag(b, wire.MapEntryFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		b = wire.AppendTag(b, wire.MapEntryKeyFieldNumber, x.keyCodec.WireType())
		b = x.keyCodec.Marshal(b, k)
		if b, err = wire.MarshalMessage(b, wire.MapEntryValueFieldNumber, v); err != nil {
			return b, err
		}
		b = wire.FinishSpeculativeLength(b, pos)
	}
	return b, err
}

func (x *MapMessage[K, T, V]) MarshalChange(b []byte) ([]byte, error) {
	var pos int
	var err error
	if x.cleared {
		if b, err = wire.MarshalBool(b, wire.MapClearFieldNumber, true); err != nil {
			return b, err
		}
	}
	if len(x.deleted) > 0 {
		b = wire.AppendTag(b, wire.MapDeleteFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		for k := range x.deleted {
			b = x.keyCodec.Marshal(b, k)
		}
		b = wire.FinishSpeculativeLength(b, pos)
	}
	for k := range x.updated {
		v, ok := x.data[k]
		if !ok {
			continue
		}
		b = wire.AppendTag(b, wire.MapEntryFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		b = wire.AppendTag(b, wire.MapEntryKeyFieldNumber, x.keyCodec.WireType())
		b = x.keyCodec.Marshal(b, k)
		if b, err = wire.MarshalMessageChange(b, wire.MapEntryValueFieldNumber, v); err != nil {
			return b, err
		}
		b = wire.FinishSpeculativeLength(b, pos)
	}
	return b, err
}

func (x *MapMessage[K, T, V]) MarshalPersistChange(b []byte) ([]byte, error) {
	var pos int
	var err error
	if x.persistCleared {
		if b, err = wire.MarshalBool(b, wire.MapClearFieldNumber, true); err != nil {
			return b, err
		}
	}
	if len(x.persistDeleted) > 0 {
		b = wire.AppendTag(b, wire.MapDeleteFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		for k := range x.persistDeleted {
			b = x.keyCodec.Marshal(b, k)
		}
		b = wire.FinishSpeculativeLength(b, pos)
	}
	for k := range x.persistUpdated {
		v, ok := x.data[k]
		if !ok {
			continue
		}
		b = wire.AppendTag(b, wire.MapEntryFieldNumber, wire.BytesType)
		b, pos = wire.AppendSpeculativeLength(b)
		b = wire.AppendTag(b, wire.MapEntryKeyFieldNumber, x.keyCodec.WireType())
		b = x.keyCodec.Marshal(b, k)
		if b, err = wire.MarshalMessagePersistChange(b, wire.MapEntryValueFieldNumber, v); err != nil {
			return b, err
		}
		b = wire.FinishSpeculativeLength(b, pos)
	}
	return b, err
}

func (x *MapMessage[K, T, V]) UnmarshalChange(b []byte) error {
	var cleared bool
	var deleted []byte
	var updated [][]byte
	for len(b) > 0 {
		num, wtyp, tagLen, err := wire.ConsumeTag(b)
		if err != nil {
			return err
		}
		var valLen int
		err = wire.ErrUnknown
		switch num {
		case wire.MapClearFieldNumber:
			cleared, valLen, err = wire.UnmarshalBool(b[tagLen:], wtyp)
		case wire.MapDeleteFieldNumber:
			deleted, valLen, err = wire.UnmarshalBytes(b[tagLen:], wtyp)
		case wire.MapEntryFieldNumber:
			var entry []byte
			if entry, valLen, err = wire.UnmarshalBytes(b[tagLen:], wtyp); err != nil {
				break
			}
			updated = append(updated, entry)
		}
		if err == wire.ErrUnknown {
			if valLen, err = wire.ConsumeFieldValue(num, wtyp, b[tagLen:]); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		b = b[tagLen+valLen:]
	}
	if cleared {
		x.Clear()
	}
	for b := deleted; len(b) > 0; {
		k, n, err := x.keyCodec.Unmarshal(b)
		if err != nil {
			return err
		}
		b = b[n:]
		x.Delete(k)
	}
	for _, b := range updated {
		var k K
		var v []byte
		for len(b) > 0 {
			num, wtyp, tagLen, err := wire.ConsumeTag(b)
			if err != nil {
				return err
			}
			var valLen int
			err = wire.ErrUnknown
			switch num {
			case wire.MapEntryKeyFieldNumber:
				if wtyp != x.keyCodec.WireType() {
					break
				}
				k, valLen, err = x.keyCodec.Unmarshal(b[tagLen:])
			case wire.MapEntryValueFieldNumber:
				if wtyp != wire.BytesType {
					break
				}
				v, valLen, err = wire.ConsumeBytes(b[tagLen:])
			}
			if err == wire.ErrUnknown {
				if valLen, err = wire.ConsumeFieldValue(num, wtyp, b[tagLen:]); err != nil {
					return err
				}
			} else if err != nil {
				return err
			}
			b = b[tagLen+valLen:]
		}

		if c, ok := x.data[k]; !ok {
			c = x.valueType.New()
			if err := c.UnmarshalChange(v); err != nil {
				return err
			}
			x.Set(k, c)
		} else if err := c.UnmarshalChange(v); err != nil {
			return err
		}
	}
	return nil
}

func (x *MapMessage[K, T, V]) WriteJSON(e *kdsjson.Encoder) error {
	nameWriter := kdsjson.NameWriter[K]()
	e.WriteStartObject()
	keys := slices.SortedFunc(maps.Keys(x.data), x.keyCodec.Compare)
	for _, k := range keys {
		if err := nameWriter(e, k); err != nil {
			return err
		}
		if err := e.WriteValue(x.data[k]); err != nil {
			return err
		}
	}
	e.WriteEndObject()
	return nil
}
