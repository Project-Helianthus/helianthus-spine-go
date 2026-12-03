package spine

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/Project-Helianthus/helianthus-ship-go/logging"
	"github.com/Project-Helianthus/helianthus-spine-go/api"
	"github.com/Project-Helianthus/helianthus-spine-go/model"
	"github.com/Project-Helianthus/helianthus-spine-go/util"
)

type FunctionData[T any] struct {
	functionType model.FunctionType
	data         *T

	mux sync.Mutex
}

func NewFunctionData[T any](function model.FunctionType) *FunctionData[T] {
	return &FunctionData[T]{
		functionType: function,
	}
}

var _ api.FunctionDataInterface = (*FunctionData[int])(nil)

/* FunctionDataInterface */

func (r *FunctionData[T]) FunctionType() model.FunctionType {
	return r.functionType
}

func (r *FunctionData[T]) SupportsPartialWrite() bool {
	return util.Implements[T, model.Updater]()
}

func (r *FunctionData[T]) DataCopy() *T {
	r.mux.Lock()
	defer r.mux.Unlock()

	// copy the data and return it as the data can be updated
	// and newly assigned at any time otherwise we run into panics
	// because of invalid memory address or nil pointer dereference
	var copiedData T
	if r.data == nil {
		return nil
	}

	copiedData = *r.data

	return &copiedData
}

func (r *FunctionData[T]) UpdateData(remoteWrite, persist bool, newData *T, filterPartial *model.FilterType, filterDelete *model.FilterType) (any, *model.ErrorType) {
	r.mux.Lock()
	defer r.mux.Unlock()

	if filterPartial == nil && filterDelete == nil && persist {
		// The command may also be delivered to asynchronous event handlers.
		r.data = nil
		if newData != nil {
			owned := *newData
			r.data = &owned
		}
		return r.data, nil
	}

	if !r.SupportsPartialWrite() {
		return nil, model.NewErrorTypeFromString(fmt.Sprintf("partial updates are not supported for type '%s'", util.Type[T]().Name()))
	}

	owned := new(T)
	if r.data != nil {
		*owned = *r.data
		copyFunctionListRows(owned)
	}
	updater := any(owned).(model.Updater)
	data, success := updater.UpdateList(remoteWrite, persist, newData, filterPartial, filterDelete)
	if !success {
		return nil, model.NewErrorTypeFromString("update failed, likely not allowed to write")
	}
	if persist {
		r.data = owned
	}

	return data, nil
}

// Model list updates replace fields in rows of a generated list value.
// Keep those rows private without re-encoding their native scalar values.
func copyFunctionListRows[T any](owned *T) {
	value := reflect.ValueOf(owned).Elem()
	if value.Kind() != reflect.Struct {
		return
	}
	for index := 0; index < value.NumField(); index++ {
		field := value.Field(index)
		if field.Kind() != reflect.Slice || !field.CanSet() || field.IsNil() {
			continue
		}
		cloned := reflect.MakeSlice(field.Type(), field.Len(), field.Len())
		reflect.Copy(cloned, field)
		field.Set(cloned)
	}
}

func (r *FunctionData[T]) DataCopyAny() any {
	return r.DataCopy()
}

func (r *FunctionData[T]) UpdateDataAny(remoteWrite, persist bool, newData any, filterPartial *model.FilterType, filterDelete *model.FilterType) (any, *model.ErrorType) {
	data, err := r.UpdateData(remoteWrite, persist, newData.(*T), filterPartial, filterDelete)
	if err != nil {
		logging.Log().Debug(err.String())
	}

	return data, err
}
