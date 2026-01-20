package sysfetch

import (
	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/host"
	"github.com/shirou/gopsutil/mem"
)

type SysData struct {
	Uptime uint64                 `json:"uptime"`
	Memory *mem.VirtualMemoryStat `json:"memory"`
	Cpu    []cpu.InfoStat         `json:"cpu"`
	Os     *host.InfoStat         `json:"os"`
}

func Fetch() SysData {
	uptime, _ := host.Uptime()
	memory, _ := mem.VirtualMemory()
	cpu, _ := cpu.Info()
	os, _ := host.Info()
	data := SysData{
		Uptime: uptime,
		Memory: memory,
		Cpu:    cpu,
		Os:     os,
	}
	return data

}
