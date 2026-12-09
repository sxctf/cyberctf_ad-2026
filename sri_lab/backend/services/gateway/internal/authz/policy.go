package authz

import (
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	authv1 "nii-portal/gen/go/nii/auth/v1"
	notificationsv1 "nii-portal/gen/go/nii/notifications/v1"
	resultsv1 "nii-portal/gen/go/nii/results/v1"
)

type Access int

const (
	Deny Access = iota
	Public
	Authenticated
	AdminOnly
)

func (a Access) String() string {
	return [...]string{"deny", "public", "authenticated", "admin"}[a]
}

type Rule struct {
	Path   string
	Access Access
}

type Policy struct{ rules []Rule }

func NewPolicy(rules ...Rule) Policy { return Policy{rules: rules} }

func (p Policy) Lookup(method string) (Rule, bool) {
	for _, r := range p.rules {
		if pathMatches(r.Path, method) {
			return r, true
		}
	}
	return Rule{}, false
}

func svc(name string) string { return "/" + name + "/*" }

func DefaultPolicy() Policy {
	return NewPolicy(
		Rule{healthpb.Health_Check_FullMethodName, Public},

		Rule{authv1.AuthService_Register_FullMethodName, Public},
		Rule{authv1.AuthService_Login_FullMethodName, Public},
		Rule{authv1.AuthService_WhoAmI_FullMethodName, Authenticated},

		Rule{resultsv1.LabService_ListLabs_FullMethodName, Public},
		Rule{resultsv1.LabService_GetLab_FullMethodName, Public},
		Rule{resultsv1.LabService_GetLabSchedule_FullMethodName, Public},
		Rule{svc(resultsv1.LabService_ServiceDesc.ServiceName), Authenticated},
		Rule{svc(resultsv1.LabAdminService_ServiceDesc.ServiceName), AdminOnly},
		Rule{svc(resultsv1.ExperimentService_ServiceDesc.ServiceName), Authenticated},

		Rule{svc(notificationsv1.NotificationService_ServiceDesc.ServiceName), Authenticated},
	)
}
