package spine

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Project-Helianthus/helianthus-spine-go/model"
)

func TestLocalFeatureConcurrentOperations(t *testing.T) {
	const count = 128
	_, entity := createLocalDeviceAndEntity(1)
	feature := NewFeatureLocal(1, entity, model.FeatureTypeTypeMeasurement, model.RoleTypeServer)
	initial := model.FunctionTypeMeasurementListData
	feature.AddFunctionType(initial, true, false)

	start := make(chan struct{})
	var workers sync.WaitGroup
	for _, worker := range []func(){
		func() {
			for i := 0; i < count; i++ {
				function := model.FunctionType(fmt.Sprintf("testFunction%d", i))
				feature.AddFunctionType(function, true, false)
			}
		},
		func() {
			for i := 0; i < count; i++ {
				for _, function := range feature.Functions() {
					if function == "" {
						t.Error("Functions returned an empty function")
					}
				}
			}
		},
		func() {
			for i := 0; i < count; i++ {
				for _, property := range feature.Information().Description.SupportedFunction {
					if property.Function == nil || property.PossibleOperations.Read == nil {
						t.Error("Information returned an incomplete readable function")
					}
				}
			}
		},
		func() {
			for i := 0; i < count; i++ {
				for function, operations := range feature.Operations() {
					if function == "" || !operations.Read() || operations.Write() {
						t.Error("Operations returned an invalid read-only function")
					}
				}
			}
		},
	} {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			worker()
		}()
	}
	close(start)
	workers.Wait()

	if got := len(feature.Operations()); got != count+1 {
		t.Errorf("Operations returned %d functions, want %d", got, count+1)
	}
}

func TestLocalFeatureOperationsSnapshot(t *testing.T) {
	_, entity := createLocalDeviceAndEntity(1)
	feature := NewFeatureLocal(1, entity, model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
	first := model.FunctionTypeLoadControlLimitDescriptionListData
	second := model.FunctionTypeLoadControlLimitListData
	feature.AddFunctionType(first, true, false)
	snapshot := feature.Operations()

	feature.AddFunctionType(second, false, true)
	if len(snapshot) != 1 || snapshot[first] == nil || !snapshot[first].Read() || snapshot[first].Write() {
		t.Fatal("snapshot did not retain the original read-only function")
	}
	delete(snapshot, first)

	current := feature.Operations()
	if len(current) != 2 || current[first] == nil || current[second] == nil {
		t.Fatal("mutating the snapshot affected current operations")
	}
	if current[second].Read() || !current[second].Write() {
		t.Fatal("current operations did not report the added write-only function")
	}
}
