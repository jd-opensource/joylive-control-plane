package service

import "strings"

func KeyFunc(spaceCode, serviceName string) string { return spaceCode + "-" + serviceName }

func TriKeyFunc(spaceCode, serviceName, policyType string) string {
	return spaceCode + "-" + serviceName + "-" + policyType
}

func FullKeyFunc(spaceCode, sourceApplication, targetServiceName string) string {
	return spaceCode + "-" + sourceApplication + "-" + targetServiceName
}

func SettingKeyFunc(spaceCode, serviceId string, targetNames ...string) string {
	return spaceCode + "-" + serviceId + "-" + strings.Join(targetNames, "-")
}
