package common

import (
	"context"
	"fmt"
	"time"

	"github.com/konflux-ci/application-api/api/konflux/v1alpha1"
	applicationApi "github.com/konflux-ci/application-api/api/konflux/v1alpha1"
	"github.com/konflux-ci/build-service/e2e-tests/pkg/utils"
	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Method to create a component in the kubernetes clusters.
func (s *SuiteController) CreateComponent(componentObj *v1alpha1.Component) (*v1alpha1.Component, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute*1)
	defer cancel()
	if err := s.KubeRest().Create(ctx, componentObj); err != nil {
		return nil, err
	}
	return componentObj, nil
}

// GetComponent reads and returns the component
func (s *SuiteController) GetComponent(componentName, namespace string) (v1alpha1.Component, error) {
	namespacedName := types.NamespacedName{
		Name:      componentName,
		Namespace: namespace,
	}
	component := v1alpha1.Component{}
	err := s.KubeRest().Get(context.Background(), namespacedName, &component)
	if err != nil {
		return component, err
	}
	return component, err
}

// GetComponentContainerImage returns the containerImage set in the component
func (s *SuiteController) GetComponentContainerImage(componentName, namespace string) (string, error) {
	namespacedName := types.NamespacedName{
		Name:      componentName,
		Namespace: namespace,
	}
	component := v1alpha1.Component{}
	err := s.KubeRest().Get(context.Background(), namespacedName, &component)
	if err != nil {
		return "", err
	}
	return component.Spec.ContainerImage, nil
}

// DeleteComponent removes the Component object
func (s *SuiteController) DeleteComponent(name, namespace string) error {
	componentObj := v1alpha1.Component{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
		},
	}
	if err := s.KubeRest().Delete(context.Background(), &componentObj); err != nil {
		if !k8sErrors.IsNotFound(err) {
			return fmt.Errorf("error deleting component: %+v", err)
		}
	}
	return nil
}

// WaitForComponentVersionOnboardingToSucceed waits for component version status to be succeeded
func (s *SuiteController) WaitForComponentVersionOnboardingToSucceed(componentName, namespace, testVersionName string) error {
	namespacedName := types.NamespacedName{
		Name:      componentName,
		Namespace: namespace,
	}
	componentObj := v1alpha1.Component{}

	err := utils.WaitUntil(func() (done bool, err error) {
		if err := s.KubeRest().Get(context.Background(), namespacedName, &componentObj); err != nil {
			fmt.Printf("failed to get component %s with error: %v\n", componentName, err)
			return false, nil
		}
		for _, version := range componentObj.Status.Versions {
			if version.Name == testVersionName && version.OnboardingStatus == "succeeded" {
				return true, nil
			}
			fmt.Printf("current status for version: %v\n", version)
		}
		return false, nil
	}, 2*time.Minute)

	return err
}

// ComponentVersionShouldNotExistsInStatus checks if a specific version exists in the component status
func (s *SuiteController) ComponentVersionShouldNotExistsInStatus(componentName, namespace, versionName string) (bool, error) {
	namespacedName := types.NamespacedName{
		Name:      componentName,
		Namespace: namespace,
	}
	componentObj := v1alpha1.Component{}
	if err := s.KubeRest().Get(context.Background(), namespacedName, &componentObj); err != nil {
		fmt.Printf("failed to get component %s with error: %v\n", componentName, err)
		return false, nil
	}
	for _, version := range componentObj.Status.Versions {
		if version.Name == versionName {
			return false, nil
		}
	}
	return true, nil
}

// OnboardNewComponentVersion add a new version to the component
func (s *SuiteController) OnboardNewComponentVersion(componentName, namespace string, newVersion applicationApi.ComponentVersion) error {
	namespacedName := types.NamespacedName{
		Name:      componentName,
		Namespace: namespace,
	}
	componentObj := v1alpha1.Component{}
	err := s.KubeRest().Get(context.Background(), namespacedName, &componentObj)
	if err != nil {
		return err
	}
	patch := client.MergeFrom(componentObj.DeepCopy())
	componentObj.Spec.Actions.CreateConfiguration.Version = newVersion.Name
	componentObj.Spec.Source.Versions = append(componentObj.Spec.Source.Versions, newVersion)
	err = s.KubeRest().Patch(context.Background(), &componentObj, patch)
	if err != nil {
		return err
	}
	return nil
}

// UpdateVersionList add a new version and removes a old version
func (s *SuiteController) UpdateVersionList(componentName, namespace string, newVersionToAdd applicationApi.ComponentVersion, oldVersionName string) error {
	namespacedName := types.NamespacedName{
		Name:      componentName,
		Namespace: namespace,
	}
	componentObj := v1alpha1.Component{}
	err := s.KubeRest().Get(context.Background(), namespacedName, &componentObj)
	if err != nil {
		return err
	}
	patch := client.MergeFrom(componentObj.DeepCopy())
	// Add new version
	componentObj.Spec.Actions.CreateConfiguration.Version = newVersionToAdd.Name
	componentObj.Spec.Source.Versions = append(componentObj.Spec.Source.Versions, newVersionToAdd)
	// Remove old version
	for i, componentVersion := range componentObj.Spec.Source.Versions {
		if componentVersion.Name == oldVersionName {
			componentObj.Spec.Source.Versions = append(componentObj.Spec.Source.Versions[:i], componentObj.Spec.Source.Versions[i+1:]...)
		}
	}
	err = s.KubeRest().Patch(context.Background(), &componentObj, patch)
	if err != nil {
		return err
	}
	return nil
}

// RemoveComponentVersion removes a version from component versions
func (s *SuiteController) RemoveComponentVersion(componentName, namespace string, versionName string) error {
	namespacedName := types.NamespacedName{
		Name:      componentName,
		Namespace: namespace,
	}
	componentObj := v1alpha1.Component{}
	err := s.KubeRest().Get(context.Background(), namespacedName, &componentObj)
	if err != nil {
		return err
	}
	patch := client.MergeFrom(componentObj.DeepCopy())
	// Remove version
	for i, componentVersion := range componentObj.Spec.Source.Versions {
		if componentVersion.Name == versionName {
			componentObj.Spec.Source.Versions = append(componentObj.Spec.Source.Versions[:i], componentObj.Spec.Source.Versions[i+1:]...)
		}
	}
	err = s.KubeRest().Patch(context.Background(), &componentObj, patch)
	if err != nil {
		return err
	}
	return nil
}

// SetSkipOffBoarding sets the skip-offboardin-pr to true in component
func (s *SuiteController) SetSkipOffBoardingPR(componentName, namespace string) error {
	namespacedName := types.NamespacedName{
		Name:      componentName,
		Namespace: namespace,
	}
	componentObj := v1alpha1.Component{}
	err := s.KubeRest().Get(context.Background(), namespacedName, &componentObj)
	if err != nil {
		return err
	}
	patch := client.MergeFrom(componentObj.DeepCopy())
	componentObj.Spec.SkipOffboardingPr = true
	err = s.KubeRest().Patch(context.Background(), &componentObj, patch)
	if err != nil {
		return err
	}
	return nil
}
