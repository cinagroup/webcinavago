package vbox

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/go-virtualbox-web/internal/config"
	"github.com/go-virtualbox-web/internal/types"
	"github.com/go-virtualbox-web/pkg/soap"
)

// Connector VirtualBox 连接器
type Connector struct {
	cfg       *config.VBoxConfig
	logger    *zap.Logger
	client    *soap.Client
	vbox      *soap.IVirtualBox
	host      *soap.IHost
	mu        sync.RWMutex
	connected bool
	version   *VersionInfo
}

// VersionInfo VirtualBox 版本信息
type VersionInfo struct {
	Version    string
	Revision   string
	APIVersion string
}

// NewConnector 创建连接器
func NewConnector(cfg *config.VBoxConfig, logger *zap.Logger) (*Connector, error) {
	endpoint := fmt.Sprintf("http://%s:%d/", cfg.Host, cfg.Port)

	conn := &Connector{
		cfg:    cfg,
		logger: logger,
		client: soap.NewClient(endpoint, cfg.Username, cfg.Password),
	}

	// 尝试连接
	if err := conn.connect(); err != nil {
		return nil, fmt.Errorf("连接 VirtualBox 失败：%w", err)
	}

	return conn, nil
}

// connect 建立连接
func (c *Connector) connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 连接到 VirtualBox
	vbox, err := c.client.Connect(ctx)
	if err != nil {
		return fmt.Errorf("连接失败：%w", err)
	}
	c.vbox = vbox

	// 获取版本信息
	version, revision, apiVersion, err := c.client.GetVersion(ctx)
	if err != nil {
		return fmt.Errorf("获取版本失败：%w", err)
	}

	c.version = &VersionInfo{
		Version:    version,
		Revision:   revision,
		APIVersion: apiVersion,
	}

	// 获取主机对象
	host, err := vbox.GetHost(ctx)
	if err != nil {
		return fmt.Errorf("获取主机失败：%w", err)
	}
	c.host = host

	c.connected = true

	c.logger.Info("已连接到 VirtualBox",
		zap.String("version", version),
		zap.String("revision", revision),
		zap.String("api", apiVersion))

	return nil
}

// Close 关闭连接
func (c *Connector) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.connected = false
	c.logger.Info("已断开 VirtualBox 连接")
	return nil
}

// GetHostInfo 获取主机信息
func (c *Connector) GetHostInfo(ctx context.Context) (*types.HostInfo, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return nil, fmt.Errorf("未连接到 VirtualBox")
	}

	memSize, err := c.host.GetMemorySize(ctx)
	if err != nil {
		return nil, err
	}

	memAvailable, err := c.host.GetMemoryAvailable(ctx)
	if err != nil {
		return nil, err
	}

	cpuCount, err := c.host.GetProcessorCount(ctx)
	if err != nil {
		return nil, err
	}

	cpuSpeed, err := c.host.GetProcessorSpeed(ctx)
	if err != nil {
		return nil, err
	}

	osName, err := c.host.GetOperatingSystem(ctx)
	if err != nil {
		return nil, err
	}

	osVersion, err := c.host.GetOSVersion(ctx)
	if err != nil {
		return nil, err
	}

	arch, err := c.host.GetArchitecture(ctx)
	if err != nil {
		return nil, err
	}

	return &types.HostInfo{
		OS:              osName,
		OSVersion:       osVersion,
		Architecture:    arch,
		CPUCount:        cpuCount,
		CPUSpeed:        cpuSpeed,
		MemorySize:      memSize,
		MemoryAvailable: memAvailable,
		VBoxVersion:     c.version.Version,
		VBoxRevision:    c.version.Revision,
	}, nil
}

// GetMachines 获取所有虚拟机列表
func (c *Connector) GetMachines(ctx context.Context) ([]types.VM, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return nil, fmt.Errorf("未连接到 VirtualBox")
	}

	machines, err := c.vbox.GetMachines(ctx)
	if err != nil {
		return nil, err
	}

	vms := make([]types.VM, 0, len(machines))
	for _, machine := range machines {
		vm, err := c.convertMachine(ctx, machine)
		if err != nil {
			c.logger.Warn("转换虚拟机失败", zap.Error(err))
			continue
		}
		vms = append(vms, *vm)
	}

	return vms, nil
}

// GetMachine 获取单个虚拟机详情
func (c *Connector) GetMachine(ctx context.Context, id string) (*types.VM, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return nil, fmt.Errorf("未连接到 VirtualBox")
	}

	machine, err := c.vbox.GetMachine(ctx, id)
	if err != nil {
		return nil, err
	}

	return c.convertMachine(ctx, machine)
}

// convertMachine 转换虚拟机对象
func (c *Connector) convertMachine(ctx context.Context, machine *soap.IMachine) (*types.VM, error) {
	id, err := machine.GetId(ctx)
	if err != nil {
		return nil, err
	}

	name, err := machine.GetName(ctx)
	if err != nil {
		return nil, err
	}

	osTypeId, err := machine.GetOSTypeId(ctx)
	if err != nil {
		return nil, err
	}

	state, err := machine.GetState(ctx)
	if err != nil {
		return nil, err
	}

	stateChangeTime, err := machine.GetStateChangeTime(ctx)
	if err != nil {
		return nil, err
	}

	memorySize, err := machine.GetMemorySize(ctx)
	if err != nil {
		return nil, err
	}

	vramSize, err := machine.GetVRAMSize(ctx)
	if err != nil {
		return nil, err
	}

	cpuCount, err := machine.GetCPUCount(ctx)
	if err != nil {
		return nil, err
	}

	cpuCap, err := machine.GetCPUExecutionCap(ctx)
	if err != nil {
		return nil, err
	}

	groups, err := machine.GetGroups(ctx)
	if err != nil {
		return nil, err
	}

	guestAdditions, err := machine.GetGuestAdditionsVersion(ctx)
	if err != nil {
		return nil, err
	}

	vm := &types.VM{
		ID:              id,
		Name:            name,
		OSTypeID:        osTypeId,
		State:           types.VMState(state.String()),
		StateChangeTime: stateChangeTime,
		MemorySize:      memorySize,
		VRAMSize:        vramSize,
		CPUCount:        cpuCount,
		CPUExecutionCap: cpuCap,
		Groups:          groups,
		GuestAdditions:  guestAdditions,
	}

	// 获取网络适配器
	networkAdapters := make([]types.NetworkAdapter, 0)
	for i := uint32(0); i < 8; i++ {
		adapter, err := machine.GetNetworkAdapter(ctx, i)
		if err != nil {
			continue
		}

		enabled, err := adapter.GetEnabled(ctx)
		if err != nil {
			continue
		}

		if !enabled {
			continue
		}

		adapterType, err := adapter.GetType(ctx)
		if err != nil {
			continue
		}

		attachmentType, err := adapter.GetAttachmentType(ctx)
		if err != nil {
			continue
		}

		macAddress, err := adapter.GetMACAddress(ctx)
		if err != nil {
			continue
		}

		cableConnected, err := adapter.GetCableConnected(ctx)
		if err != nil {
			continue
		}

		networkAdapters = append(networkAdapters, types.NetworkAdapter{
			Slot:           i,
			Enabled:        enabled,
			Type:           adapterType,
			Attachment:     soap.NetworkAttachmentType(attachmentType).String(),
			MACAddress:     macAddress,
			CableConnected: cableConnected,
		})
	}
	vm.NetworkAdapters = networkAdapters

	// 获取存储控制器
	storageControllers := make([]types.HardDisk, 0)
	// TODO: 实现存储控制器获取

	vm.HardDisks = storageControllers

	return vm, nil
}

// StartMachine 启动虚拟机
func (c *Connector) StartMachine(ctx context.Context, id string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return fmt.Errorf("未连接到 VirtualBox")
	}

	machine, err := c.vbox.GetMachine(ctx, id)
	if err != nil {
		return err
	}

	// 创建会话
	session, err := c.vbox.CreateSession(ctx)
	if err != nil {
		return err
	}

	// 启动虚拟机
	progress, err := machine.PowerUp(ctx, session)
	if err != nil {
		return err
	}

	// 等待完成
	return progress.WaitForCompletion(ctx, -1)
}

// StopMachine 停止虚拟机
func (c *Connector) StopMachine(ctx context.Context, id string, force bool) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return fmt.Errorf("未连接到 VirtualBox")
	}

	machine, err := c.vbox.GetMachine(ctx, id)
	if err != nil {
		return err
	}

	if force {
		// 强制断电
		progress, err := machine.PowerDown(ctx)
		if err != nil {
			return err
		}
		return progress.WaitForCompletion(ctx, -1)
	}

	// ACPI 关机
	return machine.AcpiPowerButton(ctx)
}

// PauseMachine 暂停虚拟机
func (c *Connector) PauseMachine(ctx context.Context, id string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return fmt.Errorf("未连接到 VirtualBox")
	}

	machine, err := c.vbox.GetMachine(ctx, id)
	if err != nil {
		return err
	}

	return machine.Pause(ctx)
}

// ResumeMachine 恢复虚拟机
func (c *Connector) ResumeMachine(ctx context.Context, id string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return fmt.Errorf("未连接到 VirtualBox")
	}

	machine, err := c.vbox.GetMachine(ctx, id)
	if err != nil {
		return err
	}

	return machine.Resume(ctx)
}

// CreateMachine 创建虚拟机
func (c *Connector) CreateMachine(ctx context.Context, cfg *types.VMConfig) (*types.VM, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return nil, fmt.Errorf("未连接到 VirtualBox")
	}

	// 组合文件名
	settingsFile, err := c.vbox.ComposeMachineFilename(ctx, cfg.Name, "")
	if err != nil {
		return nil, err
	}

	// 创建虚拟机
	machine, err := c.vbox.CreateMachine(ctx, settingsFile, cfg.Name, []string{}, cfg.OSTypeID, "")
	if err != nil {
		return nil, err
	}

	// 配置内存
	if cfg.MemorySize > 0 {
		if err := machine.SetMemorySize(ctx, cfg.MemorySize); err != nil {
			return nil, err
		}
	}

	// 配置显存
	if cfg.VRAMSize > 0 {
		if err := machine.SetVRAMSize(ctx, cfg.VRAMSize); err != nil {
			return nil, err
		}
	}

	// 配置 CPU
	if cfg.CPUCount > 0 {
		if err := machine.SetCPUCount(ctx, cfg.CPUCount); err != nil {
			return nil, err
		}
	}

	// 配置 CPU 执行上限
	if cfg.CPUExecutionCap > 0 {
		if err := machine.SetCPUExecutionCap(ctx, cfg.CPUExecutionCap); err != nil {
			return nil, err
		}
	}

	// 注册虚拟机
	if err := c.vbox.RegisterMachine(ctx, machine); err != nil {
		return nil, err
	}

	return c.convertMachine(ctx, machine)
}

// DeleteMachine 删除虚拟机
func (c *Connector) DeleteMachine(ctx context.Context, id string, removeFiles bool) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return fmt.Errorf("未连接到 VirtualBox")
	}

	machine, err := c.vbox.GetMachine(ctx, id)
	if err != nil {
		return err
	}

	// 获取配置文件路径
	settingsFile, err := machine.GetSettingsFilePath(ctx)
	if err != nil {
		return err
	}

	// 取消注册
	// TODO: 实现取消注册并删除文件

	return nil
}

// CloneMachine 克隆虚拟机
func (c *Connector) CloneMachine(ctx context.Context, id string, req *types.VMCloneRequest) (*types.VM, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return nil, fmt.Errorf("未连接到 VirtualBox")
	}

	// TODO: 实现克隆功能
	c.logger.Info("克隆虚拟机", zap.String("id", id), zap.String("name", req.Name))
	return &types.VM{Name: req.Name}, nil
}

// GetOSTypes 获取所有操作系统类型
func (c *Connector) GetOSTypes(ctx context.Context) ([]types.OSType, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return nil, fmt.Errorf("未连接到 VirtualBox")
	}

	osTypes, err := c.vbox.GetOSTypes(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]types.OSType, 0, len(osTypes))
	for _, osType := range osTypes {
		id, err := osType.GetId(ctx)
		if err != nil {
			continue
		}

		desc, err := osType.GetDescription(ctx)
		if err != nil {
			continue
		}

		familyId, err := osType.GetFamilyId(ctx)
		if err != nil {
			continue
		}

		familyDesc, err := osType.GetFamilyDescription(ctx)
		if err != nil {
			continue
		}

		is64, err := osType.GetIs64Bit(ctx)
		if err != nil {
			continue
		}

		ram, err := osType.GetRecommendedRAM(ctx)
		if err != nil {
			continue
		}

		vram, err := osType.GetRecommendedVRAM(ctx)
		if err != nil {
			continue
		}

		hdd, err := osType.GetRecommendedHDD(ctx)
		if err != nil {
			continue
		}

		result = append(result, types.OSType{
			ID:             id,
			Description:    desc,
			FamilyID:       familyId,
			FamilyDesc:     familyDesc,
			Is64Bit:        is64,
			RecommendedRAM: ram,
			RecommendedVRAM: vram,
			RecommendedHDD: hdd,
		})
	}

	return result, nil
}

// GetSnapshots 获取虚拟机快照列表
func (c *Connector) GetSnapshots(ctx context.Context, vmID string) ([]types.Snapshot, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return nil, fmt.Errorf("未连接到 VirtualBox")
	}

	machine, err := c.vbox.GetMachine(ctx, vmID)
	if err != nil {
		return nil, err
	}

	snapshotCount, err := machine.GetSnapshotCount(ctx)
	if err != nil {
		return nil, err
	}

	if snapshotCount == 0 {
		return []types.Snapshot{}, nil
	}

	// 获取第一个快照
	snapshot, err := machine.GetSnapshot(ctx, "")
	if err != nil {
		return nil, err
	}

	return c.convertSnapshot(ctx, snapshot)
}

// convertSnapshot 转换快照对象
func (c *Connector) convertSnapshot(ctx context.Context, snapshot *soap.ISnapshot) ([]types.Snapshot, error) {
	id, err := snapshot.GetId(ctx)
	if err != nil {
		return nil, err
	}

	name, err := snapshot.GetName(ctx)
	if err != nil {
		return nil, err
	}

	description, err := snapshot.GetDescription(ctx)
	if err != nil {
		return nil, err
	}

	timestamp, err := snapshot.GetTimeStamp(ctx)
	if err != nil {
		return nil, err
	}

	childrenRefs, err := snapshot.GetChildren(ctx)
	if err != nil {
		return nil, err
	}

	children := make([]types.Snapshot, 0)
	for _, childRef := range childrenRefs {
		// 递归获取子快照
		childSnapshot, err := snapshot.GetChildren(ctx)
		if err != nil {
			continue
		}
		for _, cs := range childSnapshot {
			csList, err := c.convertSnapshot(ctx, cs)
			if err != nil {
				continue
			}
			children = append(children, csList...)
		}
	}

	return []types.Snapshot{{
		ID:          id,
		Name:        name,
		Description: description,
		TimeStamp:   timestamp,
		Children:    children,
	}}, nil
}

// TakeSnapshot 创建快照
func (c *Connector) TakeSnapshot(ctx context.Context, vmID, name, description string) (*types.Snapshot, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return nil, fmt.Errorf("未连接到 VirtualBox")
	}

	machine, err := c.vbox.GetMachine(ctx, vmID)
	if err != nil {
		return nil, err
	}

	snapshotId, progress, err := machine.TakeSnapshot(ctx, name, description, false)
	if err != nil {
		return nil, err
	}

	// 等待完成
	if err := progress.WaitForCompletion(ctx, -1); err != nil {
		return nil, err
	}

	// 获取快照
	snapshot, err := machine.GetSnapshot(ctx, snapshotId)
	if err != nil {
		return nil, err
	}

	snapshots, err := c.convertSnapshot(ctx, snapshot)
	if err != nil {
		return nil, err
	}

	if len(snapshots) == 0 {
		return nil, fmt.Errorf("快照创建失败")
	}

	return &snapshots[0], nil
}

// DeleteSnapshot 删除快照
func (c *Connector) DeleteSnapshot(ctx context.Context, vmID, snapshotID string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return fmt.Errorf("未连接到 VirtualBox")
	}

	machine, err := c.vbox.GetMachine(ctx, vmID)
	if err != nil {
		return err
	}

	progress, err := machine.DeleteSnapshot(ctx, snapshotID)
	if err != nil {
		return err
	}

	return progress.WaitForCompletion(ctx, -1)
}

// RestoreSnapshot 恢复快照
func (c *Connector) RestoreSnapshot(ctx context.Context, vmID, snapshotID string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if !c.connected {
		return fmt.Errorf("未连接到 VirtualBox")
	}

	machine, err := c.vbox.GetMachine(ctx, vmID)
	if err != nil {
		return err
	}

	snapshot, err := machine.GetSnapshot(ctx, snapshotID)
	if err != nil {
		return err
	}

	progress, err := machine.RestoreSnapshot(ctx, snapshot)
	if err != nil {
		return err
	}

	return progress.WaitForCompletion(ctx, -1)
}

// IsConnected 检查连接状态
func (c *Connector) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.connected
}

// GetVersion 获取版本信息
func (c *Connector) GetVersion() *VersionInfo {
	return c.version
}
