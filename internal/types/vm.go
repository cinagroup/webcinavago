package types

import "time"

// VM 虚拟机信息
type VM struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	Description     string        `json:"description"`
	OSType          string        `json:"os_type"`
	OSTypeID        string        `json:"os_type_id"`
	State           VMState       `json:"state"`
	StateChangeTime time.Time     `json:"state_change_time"`
	MemorySize      uint32        `json:"memory_size"` // MB
	VRAMSize        uint32        `json:"vram_size"`   // MB
	CPUCount        uint32        `json:"cpu_count"`
	CPUExecutionCap uint32        `json:"cpu_execution_cap"`
	HardDisks       []HardDisk    `json:"hard_disks"`
	NetworkAdapters []NetworkAdapter `json:"network_adapters"`
	USBControllers  []USBController  `json:"usb_controllers"`
	Snapshots       []Snapshot    `json:"snapshots"`
	Groups          []string      `json:"groups"`
	GuestAdditions  string        `json:"guest_additions"`
	ForwardedPorts  []PortForward `json:"forwarded_ports"`
}

// VMState 虚拟机状态
type VMState string

const (
	VMStateNull           VMState = "Null"
	VMStatePoweredOff     VMState = "PoweredOff"
	VMStateSaved          VMState = "Saved"
	VMStateTeleported     VMState = "Teleported"
	VMStateAborted        VMState = "Aborted"
	VMStateAcpiShutdown   VMState = "AcpiShutdown"
	VMStateDeleting       VMState = "Deleting"
	VMStateRunning        VMState = "Running"
	VMStatePaused         VMState = "Paused"
	VMStateStuck          VMState = "Stuck"
	VMStateTeleporting    VMState = "Teleporting"
	VMStateLiveSnapshotting VMState = "LiveSnapshotting"
	VMStateStarting       VMState = "Starting"
	VMStateStopping       VMState = "Stopping"
	VMStateSaving         VMState = "Saving"
	VMStateRestoring      VMState = "Restoring"
	VMStateTeleportedPaused VMState = "TeleportedPaused"
	VMStateOnlineSnapshotting VMState = "OnlineSnapshotting"
	VMStateBugCheck       VMState = "BugCheck"
)

// HardDisk 虚拟硬盘
type HardDisk struct {
	ID          string `json:"id"`
	Location    string `json:"location"`
	Format      string `json:"format"` // VDI, VMDK, VHD
	Size        uint64 `json:"size"`   // bytes
	SizeActual  uint64 `json:"size_actual"`
	Type        string `json:"type"`   // Normal, Immutable, Writethrough
	Parent      string `json:"parent"`
	Children    []string `json:"children"`
}

// NetworkAdapter 网络适配器
type NetworkAdapter struct {
	Slot         uint32 `json:"slot"`
	Enabled      bool   `json:"enabled"`
	Type         string `json:"type"` // Am79C970A, Am79C973, etc.
	Attachment   string `json:"attachment"` // Null, NAT, Bridged, Internal, Generic, etc.
	BridgedInterface string `json:"bridged_interface"`
	InternalNetwork  string `json:"internal_network"`
	GenericDriver    string `json:"generic_driver"`
	CableConnected   bool   `json:"cable_connected"`
	LineSpeed        uint64 `json:"line_speed"`
	MACAddress       string `json:"mac_address"`
	TrunkType        string `json:"trunk_type"`
}

// USBController USB 控制器
type USBController struct {
	Name     string `json:"name"`
	Enabled  bool   `json:"enabled"`
	Version  string `json:"version"` // 1.0, 2.0, 3.0
}

// Snapshot 虚拟机快照
type Snapshot struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	TimeStamp   time.Time `json:"timestamp"`
	Children    []Snapshot `json:"children"`
}

// PortForward 端口转发规则
type PortForward struct {
	Name      string `json:"name"`
	Protocol  string `json:"protocol"` // TCP, UDP
	HostIP    string `json:"host_ip"`
	HostPort  uint16 `json:"host_port"`
	GuestIP   string `json:"guest_ip"`
	GuestPort uint16 `json:"guest_port"`
}

// VMConfig 虚拟机配置请求
type VMConfig struct {
	Name            string        `json:"name"`
	OSTypeID        string        `json:"os_type_id"`
	MemorySize      uint32        `json:"memory_size"`
	VRAMSize        uint32        `json:"vram_size"`
	CPUCount        uint32        `json:"cpu_count"`
	CPUExecutionCap uint32        `json:"cpu_execution_cap"`
	HardDisks       []HardDiskConfig `json:"hard_disks"`
	NetworkAdapters []NetworkAdapterConfig `json:"network_adapters"`
}

// HardDiskConfig 硬盘配置
type HardDiskConfig struct {
	Controller string `json:"controller"` // SATA, IDE, SCSI
	Port       uint32 `json:"port"`
	Device     uint32 `json:"device"`
	Image      string `json:"image"` // 磁盘文件路径
	Size       uint64 `json:"size"`  // 创建新磁盘时指定
}

// NetworkAdapterConfig 网络适配器配置
type NetworkAdapterConfig struct {
	Slot       uint32 `json:"slot"`
	Enabled    bool   `json:"enabled"`
	Type       string `json:"type"`
	Attachment string `json:"attachment"`
}

// VMAction 虚拟机操作
type VMAction string

const (
	VMActionStart      VMAction = "start"
	VMActionStop       VMAction = "stop"
	VMActionReset      VMAction = "reset"
	VMActionPause      VMAction = "pause"
	VMActionResume     VMAction = "resume"`
	VMActionSave       VMAction = "save"
	VMActionDiscard    VMAction = "discard"
	VMActionPowerOff   VMAction = "poweroff"
	VMActionAcpiShutdown VMAction = "acpi_shutdown"
)

// VMCloneType 克隆类型
type VMCloneType string

const (
	VMCloneTypeFull  VMCloneType = "full"
	VMCloneTypeLinked VMCloneType = "linked"
)

// VMCloneRequest 克隆虚拟机请求
type VMCloneRequest struct {
	Name        string      `json:"name"`
	CloneType   VMCloneType `json:"clone_type"`
	SnapshotID  string      `json:"snapshot_id,omitempty"`
	ReassignMAC bool        `json:"reassign_mac"`
}

// OSType 操作系统类型
type OSType struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	FamilyID    string `json:"family_id"`
	FamilyDesc  string `json:"family_desc"`
	Is64Bit     bool   `json:"is_64bit"`
	RecommendedRAM uint32 `json:"recommended_ram"`
	RecommendedVRAM uint32 `json:"recommended_vram"`
	RecommendedHDD uint64 `json:"recommended_hdd"`
	RecommendedPAE bool   `json:"recommended_pae"`
	RecommendedHWVirt bool `json:"recommended_hwvirt"`
	RecommendedNestedPaging bool `json:"recommended_nested_paging"`
	RecommendedLargePages bool `json:"recommended_large_pages"`
	RecommendedIOAPIC bool `json:"recommended_ioapic"`
	RecommendedX2APIC bool `json:"recommended_x2apic"`
	RecommendedEFI bool `json:"recommended_efi"`
	RecommendedUSB bool `json:"recommended_usb"`
	RecommendedUSB3 bool `json:"recommended_usb3"`
}

// HostInfo 主机信息
type HostInfo struct {
	OS                string `json:"os"`
	OSVersion         string `json:"os_version"`
	Architecture      string `json:"architecture"`
	CPUCount          uint32 `json:"cpu_count"`
	CPUSpeed          uint32 `json:"cpu_speed"` // MHz
	MemorySize        uint64 `json:"memory_size"` // bytes
	MemoryAvailable   uint64 `json:"memory_available"`
	HardDisks         []HostDisk `json:"hard_disks"`
	NetworkInterfaces []NetworkInterface `json:"network_interfaces"`
	USBDevices        []USBDevice `json:"usb_devices"`
	VBoxVersion       string `json:"vbox_version"`
	VBoxRevision      string `json:"vbox_revision"`
}

// HostDisk 主机磁盘
type HostDisk struct {
	Path       string `json:"path"`
	Filesystem string `json:"filesystem"`
	Size       uint64 `json:"size"`
	Free       uint64 `json:"free"`
}

// NetworkInterface 网络接口
type NetworkInterface struct {
	Name      string `json:"name"`
	IPAddress string `json:"ip_address"`
	Netmask   string `json:"netmask"`
	Status    string `json:"status"` // Up, Down
	Type      string `json:"type"`   // Ethernet, Loopback, etc.
}

// USBDevice USB 设备
type USBDevice struct {
	ID       string `json:"id"`
	VendorID uint16 `json:"vendor_id"`
	ProductID uint16 `json:"product_id"`
	Revision uint16 `json:"revision"`
	Manufacturer string `json:"manufacturer"`
	Product   string `json:"product"`
	Serial    string `json:"serial"`
	InUseBy   string `json:"in_use_by"` // VM ID or empty
}
