package pkgresponse

import (
	"encoding/json"
	"math"
	"net/http"
	"time"
	"transaction-service/configs/constants"
	pkgerror "transaction-service/pkg/errors"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const (
	RequestID     string = "requestID"
	DeviceID      string = "deviceID"
	RequestData   string = "requestData"
	RequestHeader string = "headers"
	ServiceSource string = "source"
	APIURL        string = "apiURL"
	APIMethod     string = "apiMethod"
	ApkVersion    string = "apkVersion"
)

type Meta struct {
	Page      int `json:"page,omitempty"`
	PerPage   int `json:"perPage,omitempty"`
	Total     int `json:"total"`
	TotalPage int `json:"totalPage,omitempty"`
}

type ResponseMessage struct {
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

type IResponse interface {
	// It used to return http response when it's ok
	HTTPSuccess(ctx *gin.Context, message string, data interface{}, meta *Meta, statusCode int)

	// It used to return http response when has error
	HTTPError(ctx *gin.Context, err error)

	// It used to build meta response
	BuildMeta(page int, perPage int, count int64) *Meta
}

type response struct {
	logger *logrus.Logger
}

// BuildMeta implements IResponse.
func (r *response) BuildMeta(page int, perPage int, count int64) *Meta {
	x := math.Ceil(float64(count) / float64(perPage))
	totalPage := int(x)
	return &Meta{
		Page:      page,
		PerPage:   perPage,
		Total:     int(count),
		TotalPage: totalPage,
	}
}

// HTTPError implements IResponse.
func (r *response) HTTPError(ctx *gin.Context, err error) {

	var requestID string

	// get request id from middleware
	getRequestID, _ := ctx.Get(RequestID)
	if getRequestID != nil {
		requestID = getRequestID.(string)
	}

	respError := pkgerror.NewError(pkgerror.UnknownError, nil)
	cerr, ok := err.(*pkgerror.Error)
	if ok {
		respError = cerr
	}

	// add meta error
	respError.Meta = &pkgerror.MetaError{
		Timestamp: time.Now().Format(constants.SQLTimestampFormat),
		RequestID: requestID,
	}

	resp, _ := json.Marshal(respError)
	ctx.Writer.Header().Set(constants.CONTENT_TYPE, constants.CONTENT_TYPE_JSON)
	ctx.Writer.WriteHeader(respError.HTTPCode)
	ctx.Writer.Write(resp)
	ctx.Abort()
}

// HTTPSuccess implements IResponse.
func (r *response) HTTPSuccess(ctx *gin.Context, message string, data interface{}, meta *Meta, statusCode int) {

	var httpStatus = http.StatusOK

	response := ResponseMessage{
		Message: message,
		Data:    data,
		Meta:    meta,
	}

	resp, _ := json.Marshal(response)
	if statusCode > 0 {
		httpStatus = statusCode
	}

	ctx.Writer.Header().Set(constants.CONTENT_TYPE, constants.CONTENT_TYPE_JSON)
	ctx.Writer.WriteHeader(httpStatus)
	ctx.Writer.Write(resp)
}

func New(
	logger *logrus.Logger,
) IResponse {
	return &response{
		logger: logger,
	}
}
