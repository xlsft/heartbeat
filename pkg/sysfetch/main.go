package sysfetch

import (
	"github.com/shirou/gopsutil/host"
)

type SysData struct {
	Uptime uint64 `json:"uptime"`
}

func Fetch() SysData {
	var data SysData 
	uptime, _ := host.Uptime()
	data.Uptime = uptime
	return data
}