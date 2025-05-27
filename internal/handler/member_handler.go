package handler

import (
	"github.com/codinomello/weebie/internal/controller"
)

type MemberHandler struct {
	MemberController *controller.MemberController
}

func NewMemberHandler(controller *controller.MemberController) *MemberHandler {
	return &MemberHandler{
		MemberController: controller,
	}
}
