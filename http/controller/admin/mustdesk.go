package admin

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

type MustDesk struct {
}

// Summary feeds the panel's home page.
func (ct *MustDesk) Summary(c *gin.Context) {
	res, err := service.AllService.AddressBookService.MustDeskSummary(time.Now())
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed")+err.Error())
		return
	}
	response.Success(c, res)
}
