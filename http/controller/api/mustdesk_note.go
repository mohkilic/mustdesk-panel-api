package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	request "github.com/lejianwen/rustdesk-api/v2/http/request/api"
	"github.com/lejianwen/rustdesk-api/v2/http/response"
	"github.com/lejianwen/rustdesk-api/v2/service"
)

// ActiveConn answers with the reference the program needs to add a note when the connection ends.
// The program asks again while the answer is empty.
func (a *Audit) ActiveConn(c *gin.Context) {
	connType, err := strconv.Atoi(c.DefaultQuery("conn_type", "0"))
	if err != nil {
		response.Error(c, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	// Same rounding as the session number in the stored record.
	session, err := strconv.ParseFloat(c.Query("session_id"), 64)
	if err != nil {
		response.Error(c, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	ref, err := service.AllService.AuditService.ConnNoteRef(c.Query("id"), strconv.FormatFloat(session, 'f', -1, 64), connType)
	if err != nil {
		response.Error(c, response.TranslateMsg(c, "OperationFailed")+err.Error())
		return
	}
	c.JSON(http.StatusOK, ref)
}

// UpdateNote stores the note written when the connection ends.
func (a *Audit) UpdateNote(c *gin.Context) {
	f := &request.AuditNoteForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Error(c, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	if err := service.AllService.AuditService.SetConnNoteByRef(f.Guid, f.Note); err != nil {
		response.Error(c, response.TranslateMsg(c, "OperationFailed")+err.Error())
		return
	}
	response.Success(c, "")
}