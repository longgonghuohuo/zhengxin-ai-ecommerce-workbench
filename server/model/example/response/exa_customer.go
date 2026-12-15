package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/example"

type ExaCustomerResponse struct {
	Customer example.ExaCustomer `json:"customer"`
}
