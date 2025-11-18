package v1

import (
	"net/http"
	"reborn/internal/model"
	"reborn/utils"
	"sync"

	"github.com/gin-gonic/gin"

	"time"
)

// simulated database
var (
	devices   []model.Device
	storelock = sync.RWMutex{}
)

// POST /api/v1/device/register
func RegisterDevice(c *gin.Context) {
	var req model.DeviceRegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "invalid request",
		})
		return
	}

	//template handle
	d := model.Device{
		ID:        req.ID,
		Name:      req.Name,
		Type:      req.Type,
		IP:        req.IP,
		Firmware:  req.Firmware,
		Status:    "offline",
		CreatedAt: time.Now(),
	}

	d.Index = uint(len(devices) + 1)
	d.CreatedAt = time.Now()
	storelock.Lock()
	defer storelock.Unlock()
	devices = append(devices, d)

	//database handle
	//TODO

	c.JSON(http.StatusOK, model.Success(d))
}

// GET /api/v1/device/list
func GetAllDevices(c *gin.Context) {
	c.JSON(http.StatusOK, model.Success(devices))
}

// GET /api/v1/device/id/:id
func GetDeviceByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "id is required",
		})
		return
	}
	//TODO
	//find from DB
	_, idx := findByID(id)
	if idx == -1 {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "invaild id, id is device MAC address",
		})
		return
	}
	c.JSON(http.StatusOK, model.Success(devices[idx]))
}

// PUT /api/v1/device/id/:id
func UpdateDeviceByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "id is required",
		})
		return
	}
	//TODO
	//find and update from DB
	_, idx := findByID(id)
	if idx == -1 {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "invaild id, id is device MAC address",
		})
		return
	}
	var req model.DeviceUpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "invalid request body",
		})
		return
	}
	//TODO
	//mutex sync
	storelock.Lock()
	defer storelock.Unlock()
	updateInfo(idx, &req)
	c.JSON(http.StatusOK, model.Success(devices[idx]))
}

// DELETE /api/v1/device/:id
func DeleteDeviceByID(c *gin.Context) {
	id := c.Param("id")

	_, idx := findByID(id)
	if idx == -1 {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   "invaild id , id is device MAC address",
		})
		return
	}
	storelock.Lock()
	defer storelock.Unlock()
	devices = append(devices[:idx], devices[idx+1:]...)
	c.JSON(http.StatusOK, model.Success(devices))
}

func findByID(id string) (*model.Device, int) {
	for k, v := range devices {
		if v.ID == id {
			return &v, k
		}
	}
	return nil, -1
}

func updateInfo(idx int, req *model.DeviceUpdateReq) {
	utils.MergeNonNilFields(&devices[idx], req)
}
