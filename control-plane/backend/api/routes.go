package api

import (
	"github.com/gorilla/mux"
)

func NewRouter() *mux.Router {
	router := mux.NewRouter().StrictSlash(true)

	// 集群管理
	router.HandleFunc("/api/v1/clusters", ListClusters).Methods("GET")
	router.HandleFunc("/api/v1/clusters/{id}", GetCluster).Methods("GET")
	router.HandleFunc("/api/v1/clusters", CreateCluster).Methods("POST")
	router.HandleFunc("/api/v1/clusters/{id}", UpdateCluster).Methods("PUT")
	router.HandleFunc("/api/v1/clusters/{id}", DeleteCluster).Methods("DELETE")

	// 服务管理
	router.HandleFunc("/api/v1/services", ListServices).Methods("GET")
	router.HandleFunc("/api/v1/services/{id}", GetService).Methods("GET")
	router.HandleFunc("/api/v1/services", CreateService).Methods("POST")
	router.HandleFunc("/api/v1/services/{id}", UpdateService).Methods("PUT")
	router.HandleFunc("/api/v1/services/{id}", DeleteService).Methods("DELETE")

	// 部署管理
	router.HandleFunc("/api/v1/deployments", ListDeployments).Methods("GET")
	router.HandleFunc("/api/v1/deployments/{id}", GetDeployment).Methods("GET")
	router.HandleFunc("/api/v1/deployments", CreateDeployment).Methods("POST")
	router.HandleFunc("/api/v1/deployments/{id}", UpdateDeployment).Methods("PUT")
	router.HandleFunc("/api/v1/deployments/{id}", DeleteDeployment).Methods("DELETE")
	router.HandleFunc("/api/v1/deployments/{id}/execute", ExecuteDeployment).Methods("POST")

	// 监控与分析
	router.HandleFunc("/api/v1/metrics", GetMetrics).Methods("GET")
	router.HandleFunc("/api/v1/metrics/{clusterId}", GetClusterMetrics).Methods("GET")
	router.HandleFunc("/api/v1/metrics/{clusterId}/{serviceId}", GetServiceMetrics).Methods("GET")
	router.HandleFunc("/api/v1/events", GetEvents).Methods("GET")
	router.HandleFunc("/api/v1/events/{clusterId}", GetClusterEvents).Methods("GET")

	// 拓扑与依赖
	router.HandleFunc("/api/v1/topology", GetTopology).Methods("GET")
	router.HandleFunc("/api/v1/topology/{clusterId}", GetClusterTopology).Methods("GET")
	router.HandleFunc("/api/v1/dependencies", GetDependencies).Methods("GET")
	router.HandleFunc("/api/v1/dependencies/{serviceId}", GetServiceDependencies).Methods("GET")

	// 伸缩策略
	router.HandleFunc("/api/v1/scaling-policies", ListScalingPolicies).Methods("GET")
	router.HandleFunc("/api/v1/scaling-policies/{id}", GetScalingPolicy).Methods("GET")
	router.HandleFunc("/api/v1/scaling-policies", CreateScalingPolicy).Methods("POST")
	router.HandleFunc("/api/v1/scaling-policies/{id}", UpdateScalingPolicy).Methods("PUT")
	router.HandleFunc("/api/v1/scaling-policies/{id}", DeleteScalingPolicy).Methods("DELETE")

	// 配置管理
	router.HandleFunc("/api/v1/configs", ListConfigs).Methods("GET")
	router.HandleFunc("/api/v1/configs/{id}", GetConfig).Methods("GET")
	router.HandleFunc("/api/v1/configs", CreateConfig).Methods("POST")
	router.HandleFunc("/api/v1/configs/{id}", UpdateConfig).Methods("PUT")
	router.HandleFunc("/api/v1/configs/{id}", DeleteConfig).Methods("DELETE")
	router.HandleFunc("/api/v1/configs/{id}/validate", ValidateConfig).Methods("POST")

	return router
}
