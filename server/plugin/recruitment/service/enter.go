package service

var Service = struct {
	Recruitment *RecruitmentService
}{
	Recruitment: NewRecruitmentService(nil),
}
