package resource_test

import (
	osrmv1alpha1 "github.com/itayankri/OSRM-Operator/api/v1alpha1"
	"github.com/itayankri/OSRM-Operator/internal/resource"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
)

var _ = Describe("PersistentVolumeClaim builder", func() {
	var cluster *osrmv1alpha1.OSRMCluster
	var pvcBuilder *resource.PersistentVolumeClaimBuilder

	BeforeEach(func() {
		cluster = generateOSRMCluster()
		clusterBuilder := &resource.OSRMResourceBuilder{Instance: cluster}
		pvcBuilder = clusterBuilder.PersistentVolumeClaim(cluster.Spec.Profiles[0], "1")
	})

	It("should request the storage defined in the spec", func() {
		object, err := pvcBuilder.Build()
		Expect(err).NotTo(HaveOccurred())

		pvc := object.(*corev1.PersistentVolumeClaim)
		Expect(pvc.Spec.Resources.Requests[corev1.ResourceStorage]).To(Equal(*cluster.Spec.Persistence.Storage))
	})

	It("should return an error when storage is not defined in the spec", func() {
		cluster.Spec.Persistence = osrmv1alpha1.PersistenceSpec{}

		_, err := pvcBuilder.Build()
		Expect(err).To(MatchError(ContainSubstring("spec.persistence.storage")))
	})
})
