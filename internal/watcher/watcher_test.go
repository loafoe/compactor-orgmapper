package watcher

import (
	"testing"

	xpv1 "github.com/crossplane/crossplane-runtime/v2/apis/common/v1"
	tenantv1alpha1 "github.com/loafoe/provider-orgmapper/apis/tenant/v1alpha1"
	corev1 "k8s.io/api/core/v1"
)

func TestIsReadyAndSynced(t *testing.T) {
	tests := []struct {
		name       string
		conditions []xpv1.Condition
		want       bool
	}{
		{
			name:       "no conditions",
			conditions: nil,
			want:       false,
		},
		{
			name: "ready only",
			conditions: []xpv1.Condition{
				{Type: xpv1.TypeReady, Status: corev1.ConditionTrue},
			},
			want: false,
		},
		{
			name: "synced only",
			conditions: []xpv1.Condition{
				{Type: xpv1.TypeSynced, Status: corev1.ConditionTrue},
			},
			want: false,
		},
		{
			name: "ready and synced both true",
			conditions: []xpv1.Condition{
				{Type: xpv1.TypeReady, Status: corev1.ConditionTrue},
				{Type: xpv1.TypeSynced, Status: corev1.ConditionTrue},
			},
			want: true,
		},
		{
			name: "ready true, synced false",
			conditions: []xpv1.Condition{
				{Type: xpv1.TypeReady, Status: corev1.ConditionTrue},
				{Type: xpv1.TypeSynced, Status: corev1.ConditionFalse},
			},
			want: false,
		},
		{
			name: "ready false, synced true",
			conditions: []xpv1.Condition{
				{Type: xpv1.TypeReady, Status: corev1.ConditionFalse},
				{Type: xpv1.TypeSynced, Status: corev1.ConditionTrue},
			},
			want: false,
		},
		{
			name: "ready unknown, synced true",
			conditions: []xpv1.Condition{
				{Type: xpv1.TypeReady, Status: corev1.ConditionUnknown},
				{Type: xpv1.TypeSynced, Status: corev1.ConditionTrue},
			},
			want: false,
		},
		{
			name: "both conditions with extra conditions",
			conditions: []xpv1.Condition{
				{Type: "SomeOther", Status: corev1.ConditionTrue},
				{Type: xpv1.TypeReady, Status: corev1.ConditionTrue},
				{Type: "AnotherOne", Status: corev1.ConditionFalse},
				{Type: xpv1.TypeSynced, Status: corev1.ConditionTrue},
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tenant := tenantv1alpha1.Tenant{}
			tenant.Status.Conditions = tt.conditions

			got := IsReadyAndSynced(tenant)
			if got != tt.want {
				t.Errorf("IsReadyAndSynced() = %v, want %v", got, tt.want)
			}
		})
	}
}
