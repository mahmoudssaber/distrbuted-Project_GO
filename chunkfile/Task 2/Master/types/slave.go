package types

import "fmt"

type Slave struct {
	Id     int
	Ip     string
	Port   string
	Status bool
}

func (slave Slave) GetStatus() bool   { return slave.Status }
func (slave Slave) GetIp() string     { return slave.Ip }
func (slave Slave) GetPort() string   { return slave.Port }
func (slave Slave) GetId() int        { return slave.Id }
func (slave *Slave) SetStatus(s bool) { slave.Status = s }
func (slave Slave) GetURL() string    { return fmt.Sprintf("http://%s:%s", slave.Ip, slave.Port) }

func NewSlave(id int, ip string, port string) *Slave {
	return &Slave{Id: id, Ip: ip, Port: port, Status: true}
}
