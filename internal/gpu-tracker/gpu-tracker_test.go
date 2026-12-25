package gpuTracker

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/ROCm/container-toolkit/internal/amdgpu"
)

func mockIsGPUTrackerInitialized() (bool, error) {
	return true, nil
}

func mockInitializeGPUTracker() error {
	return nil
}

// Mock for GetAMDGPUs
func mockGetAMDGPUs() ([]amdgpu.DeviceInfo, error) {
	ret := []amdgpu.DeviceInfo{
		{
			DrmDevices: []string{
				"/dev/dri/renderD128",
				"/dev/dri/card1",
			},
			PartitionType: "",
		},
		{
			DrmDevices: []string{
				"/dev/dri/renderD129",
				"/dev/dri/card2",
			},
			PartitionType: "",
		},
	}

	return ret, nil
}

// Mock for GetUniqueIdToDeviceIndexMap
func mockGetUniqueIdToDeviceIndexMap() (map[string][]int, error) {
	return map[string][]int{
		"0xef2c1799a1f3e2ed": {0},
		"ef2c1799a1f3e2ed":   {0},
		"0x1234567890abcdef": {1},
		"1234567890abcdef":   {1},
	}, nil
}

func mockParseGPUsList(gpus string) ([]int, []string, []string, error) {
	// isHexString checks if a string contains only hexadecimal characters
	isHexString := func(s string) bool {
		if len(s) == 0 {
			return false
		}
		for _, c := range s {
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
		return true
	}

	validGPUs := []int{}
	invalidGPUs := []string{}
	invalidGPUsRange := []string{}

	gpusInfo, err := mockGetAMDGPUs()
	if err != nil {
		return []int{}, []string{}, []string{}, err
	}

	if gpus == "all" || gpus == "All" || gpus == "ALL" {
		for i := 0; i < len(gpusInfo); i++ {
			validGPUs = append(validGPUs, i)
		}
		return validGPUs, []string{}, []string{}, nil
	}

	uuidToGPUIdMap, err := mockGetUniqueIdToDeviceIndexMap()
	if err != nil {
		uuidToGPUIdMap = make(map[string][]int) // Continue with empty map
	}

	for _, c := range strings.Split(gpus, ",") {
		if strings.HasPrefix(c, "0x") || strings.HasPrefix(c, "0X") ||
			(len(c) > 8 && isHexString(c)) {
			uuid := strings.ToLower(c)
			if !strings.HasPrefix(uuid, "0x") {
				uuid = "0x" + uuid
			}
			if gpuIds, exists := uuidToGPUIdMap[uuid]; exists {
				validGPUs = append(validGPUs, gpuIds...)
			} else {
				uuid = strings.TrimPrefix(uuid, "0x")
				if gpuIds, exists := uuidToGPUIdMap[uuid]; exists {
					validGPUs = append(validGPUs, gpuIds...)
				} else {
					invalidGPUs = append(invalidGPUs, c)
				}
			}
		} else if strings.Contains(c, "-") {
			devsRange := strings.SplitN(c, "-", 2)
			start, err0 := strconv.Atoi(devsRange[0])
			end, err1 := strconv.Atoi(devsRange[1])
			if err0 != nil || err1 != nil ||
				start < 0 || end < 0 || start > end {
				invalidGPUsRange = append(invalidGPUsRange, c)
			} else {
				for i := start; i <= end; i++ {
					if i < len(gpusInfo) {
						validGPUs = append(validGPUs, i)
					} else {
						invalidGPUs = append(invalidGPUs, strconv.Itoa(i))
					}
				}
			}
		} else {
			i, err := strconv.Atoi(c)
			if err == nil {
				if i >= 0 && i < len(gpusInfo) {
					validGPUs = append(validGPUs, i)
				} else {
					invalidGPUs = append(invalidGPUs, c)
				}
			} else {
				invalidGPUs = append(invalidGPUs, c)
			}
		}
	}

	sort.Ints(validGPUs)

	return validGPUs, invalidGPUs, invalidGPUsRange, nil
}

func mockReadGPUTrackerFile() (gpu_tracker_data_t, error) {
	return gpu_tracker_data_t{
		Enabled: true,
		GPUsStatus: map[int]gpu_status_t{
			0: {
				UUID:          "0xef2c1799a1f3e2ed",
				PartitionType: "",
				Accessibility: sharedAccessInt,
				ContainerIds:  []string{"container_1", "container_2"},
			},
			1: {
				UUID:          "0x1234567890abcdef",
				PartitionType: "",
				Accessibility: exclusiveAccessInt,
				ContainerIds:  []string{"container_1"},
			},
		},
		GPUsInfo: map[int]amdgpu.DeviceInfo{
			0: {
				DrmDevices: []string{
					"/dev/dri/renderD128",
					"/dev/dri/card1",
				},
				PartitionType: "",
			},
			1: {
				DrmDevices: []string{
					"/dev/dri/renderD129",
					"/dev/dri/card2",
				},
				PartitionType: "",
			},
		},
	}, nil
}

func mockWriteGPUTrackerFile(gpu_tracker_data_t) error {
	return nil
}

func mockValidateGPUsInfo(map[int]amdgpu.DeviceInfo) (bool, error) {
	return true, nil
}

func TestInterface(t *testing.T) {
	gpuTracker := &gpu_tracker_t{
		gpuTrackerLockFile:      "/tmp/gpu-tracker.lock",
		isGPUTrackerInitialized: mockIsGPUTrackerInitialized,
		initializeGPUTracker:    mockInitializeGPUTracker,
		parseGPUsList:           mockParseGPUsList,
		readGPUTrackerFile:      mockReadGPUTrackerFile,
		writeGPUTrackerFile:     mockWriteGPUTrackerFile,
		validateGPUsInfo:        mockValidateGPUsInfo,
	}

	err := gpuTracker.Init()
	Assert(t, err == nil, fmt.Sprintf("Init() returned error %v", err))

	err = gpuTracker.Enable()
	Assert(t, err == nil, fmt.Sprintf("Enable() returned error %v", err))

	err = gpuTracker.Disable()
	Assert(t, err == nil, fmt.Sprintf("Disable() returned error %v", err))

	_, err = gpuTracker.ShowStatus()
	Assert(t, err == nil, fmt.Sprintf("ShowStatus() returned error %v", err))

	_, err = gpuTracker.MakeGPUsExclusive("0,1")
	Assert(t, err == nil, fmt.Sprintf("MakeGPUsExclusive() returned error %v", err))

	_, err = gpuTracker.MakeGPUsShared("0-1")
	Assert(t, err == nil, fmt.Sprintf("MakeGPUsShared() returned error %v", err))

	// Reserve Shared GPU
	_, err = gpuTracker.ReserveGPUs("0xef2c1799a1f3e2ed", "container_3")
	Assert(t, err == nil, fmt.Sprintf("ReserveGPUs() returned error %v", err))

	// Reserve Exclusive GPU that is already assigned
	_, err = gpuTracker.ReserveGPUs("0x1234567890abcdef", "container_3")
	Assert(t, err != nil, fmt.Sprintf("ReserveGPUs() did not returned error when expected"))

	// Reserve Shared and Exclusive GPU that are already assigned
	_, err = gpuTracker.ReserveGPUs("0,0x1234567890abcdef", "container_3")
	Assert(t, err != nil, fmt.Sprintf("ReserveGPUs() did not returned error when expected"))

	err = gpuTracker.ReleaseGPUs("container_1")
	Assert(t, err == nil, fmt.Sprintf("ReleaseGPUs() returned error %v", err))
}

// newStatefulTracker returns an enabled tracker for the two mock GPUs that keeps
// its state in memory, and a function that reads the containers holding a GPU.
func newStatefulTracker(t *testing.T, access accessibility) (*gpu_tracker_t, func(int) []string) {
	t.Helper()

	data := gpu_tracker_data_t{
		Enabled: true,
		GPUsStatus: map[int]gpu_status_t{
			0: {UUID: "0xef2c1799a1f3e2ed", Accessibility: access, ContainerIds: []string{}},
			1: {UUID: "0x1234567890abcdef", Accessibility: access, ContainerIds: []string{}},
		},
	}

	tracker := &gpu_tracker_t{
		gpuTrackerLockFile:      filepath.Join(t.TempDir(), "gpu-tracker.lock"),
		isGPUTrackerInitialized: mockIsGPUTrackerInitialized,
		initializeGPUTracker:    mockInitializeGPUTracker,
		parseGPUsList:           mockParseGPUsList,
		readGPUTrackerFile:      func() (gpu_tracker_data_t, error) { return data, nil },
		writeGPUTrackerFile: func(d gpu_tracker_data_t) error {
			data = d
			return nil
		},
		validateGPUsInfo: mockValidateGPUsInfo,
	}

	return tracker, func(gpuId int) []string { return data.GPUsStatus[gpuId].ContainerIds }
}

func TestReserveGPUsRepeatedGPU(t *testing.T) {
	accessModes := map[string]accessibility{
		"shared":    sharedAccessInt,
		"exclusive": exclusiveAccessInt,
	}
	requests := []struct {
		name string
		// gpus has one entry per ReserveGPUs call. The runtime makes one call for
		// each AMD_VISIBLE_DEVICES or DOCKER_RESOURCE_* variable in the container.
		gpus []string
		want []int
	}{
		{"same index", []string{"0,0"}, []int{0}},
		{"overlapping range", []string{"0-1,1"}, []int{0, 1}},
		{"index and UUID", []string{"0,0xef2c1799a1f3e2ed"}, []int{0}},
		{"two variables", []string{"0", "0xef2c1799a1f3e2ed"}, []int{0}},
	}

	for mode, access := range accessModes {
		for _, req := range requests {
			t.Run(mode+"/"+req.name, func(t *testing.T) {
				tracker, holders := newStatefulTracker(t, access)

				for _, gpus := range req.gpus {
					got, err := tracker.ReserveGPUs(gpus, "container_1")
					if err != nil {
						t.Fatalf("ReserveGPUs(%q) returned error %v", gpus, err)
					}
					if !slices.Equal(got, req.want) {
						t.Errorf("ReserveGPUs(%q) = %v, want %v", gpus, got, req.want)
					}
				}
				for _, gpuId := range req.want {
					if got := holders(gpuId); !slices.Equal(got, []string{"container_1"}) {
						t.Errorf("GPU %d held by %v, want [container_1]", gpuId, got)
					}
				}

				if err := tracker.ReleaseGPUs("container_1"); err != nil {
					t.Fatalf("ReleaseGPUs() returned error %v", err)
				}
				for _, gpuId := range req.want {
					if got := holders(gpuId); len(got) != 0 {
						t.Errorf("GPU %d still held by %v after release", gpuId, got)
					}
				}
			})
		}
	}
}

func TestReserveGPUsExclusiveHeldByOther(t *testing.T) {
	tracker, holders := newStatefulTracker(t, exclusiveAccessInt)

	if _, err := tracker.ReserveGPUs("0", "container_1"); err != nil {
		t.Fatalf("ReserveGPUs() returned error %v", err)
	}
	if got, err := tracker.ReserveGPUs("0,0", "container_2"); err == nil {
		t.Errorf("ReserveGPUs() = %v, want error for a GPU held by another container", got)
	}
	if got := holders(0); !slices.Equal(got, []string{"container_1"}) {
		t.Errorf("GPU 0 held by %v, want [container_1]", got)
	}
}

func TestReserveGPUsRepeatedGPUTrackerDisabled(t *testing.T) {
	tracker, _ := newStatefulTracker(t, sharedAccessInt)
	if err := tracker.Disable(); err != nil {
		t.Fatalf("Disable() returned error %v", err)
	}

	got, err := tracker.ReserveGPUs("0,0", "container_1")
	if err != nil {
		t.Fatalf("ReserveGPUs() returned error %v", err)
	}
	if want := []int{0}; !slices.Equal(got, want) {
		t.Errorf("ReserveGPUs() = %v, want %v", got, want)
	}
}

func Assert(t *testing.T, b bool, errString string) {
	if !b {
		t.Error(errString)
	}
}
