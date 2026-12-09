/*
Copyright 2022 Upbound Inc.
*/

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	policy "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/adaptivetraces/policy"
	collection "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/agento11y/collection"
	evaluationrule "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/agento11y/evaluationrule"
	evaluator "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/agento11y/evaluator"
	hookrule "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/agento11y/hookrule"
	ruleaction "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/agento11y/ruleaction"
	alertenrichmentv1beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/alertenrichmentv1beta1"
	alertrulev0alpha1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/alertrulev0alpha1"
	alertrulev1beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/alertrulev1beta1"
	contactpoint "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/contactpoint"
	inhibitionrulev1beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/inhibitionrulev1beta1"
	messagetemplate "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/messagetemplate"
	mutetiming "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/mutetiming"
	notificationpolicy "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/notificationpolicy"
	receiverv1beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/receiverv1beta1"
	recordingrulev0alpha1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/recordingrulev0alpha1"
	recordingrulev1beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/recordingrulev1beta1"
	routingtreev1beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/routingtreev1beta1"
	rulegroup "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/rulegroup"
	rulesequencev0alpha1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/rulesequencev0alpha1"
	rulesequencev1beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/rulesequencev1beta1"
	templategroupv1beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/templategroupv1beta1"
	timeintervalv1beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/alerting/timeintervalv1beta1"
	custommodelrules "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/asserts/custommodelrules"
	logconfig "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/asserts/logconfig"
	notificationalertsconfig "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/asserts/notificationalertsconfig"
	profileconfig "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/asserts/profileconfig"
	promrulefile "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/asserts/promrulefile"
	stack "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/asserts/stack"
	suppressedassertionsconfig "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/asserts/suppressedassertionsconfig"
	thresholds "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/asserts/thresholds"
	traceconfig "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/asserts/traceconfig"
	automation "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/assistant/automation"
	mcpserver "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/assistant/mcpserver"
	quickstart "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/assistant/quickstart"
	rule "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/assistant/rule"
	skill "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/assistant/skill"
	termsacceptance "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/assistant/termsacceptance"
	watcher "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/assistant/watcher"
	watchercalibration "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/assistant/watchercalibration"
	accesspolicy "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/accesspolicy"
	accesspolicyrotatingtoken "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/accesspolicyrotatingtoken"
	accesspolicytoken "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/accesspolicytoken"
	appo11yconfigv1alpha1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/appo11yconfigv1alpha1"
	componentv1alpha1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/componentv1alpha1"
	dbo11yconfigv1alpha1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/dbo11yconfigv1alpha1"
	k8so11yconfigv1alpha1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/k8so11yconfigv1alpha1"
	orgmember "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/orgmember"
	plugininstallation "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/plugininstallation"
	privatedatasourceconnectnetwork "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/privatedatasourceconnectnetwork"
	privatedatasourceconnectnetworktoken "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/privatedatasourceconnectnetworktoken"
	stackcloud "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/stack"
	stackserviceaccount "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/stackserviceaccount"
	stackserviceaccountrotatingtoken "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/stackserviceaccountrotatingtoken"
	stackserviceaccounttoken "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloud/stackserviceaccounttoken"
	cloudintegration "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloudintegrations/cloudintegration"
	awsaccount "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloudprovider/awsaccount"
	awscloudwatchscrapejob "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloudprovider/awscloudwatchscrapejob"
	awsresourcemetadatascrapejob "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloudprovider/awsresourcemetadatascrapejob"
	azurecredential "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/cloudprovider/azurecredential"
	metricsendpointscrapejob "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/connections/metricsendpointscrapejob"
	datasourcecacheconfig "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/enterprise/datasourcecacheconfig"
	datasourceconfiglbacrules "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/enterprise/datasourceconfiglbacrules"
	datasourcepermission "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/enterprise/datasourcepermission"
	datasourcepermissionitem "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/enterprise/datasourcepermissionitem"
	keeperactivationv1beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/enterprise/keeperactivationv1beta1"
	keeperv1beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/enterprise/keeperv1beta1"
	report "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/enterprise/report"
	role "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/enterprise/role"
	roleassignment "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/enterprise/roleassignment"
	roleassignmentitem "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/enterprise/roleassignmentitem"
	scimconfig "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/enterprise/scimconfig"
	securevaluev1beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/enterprise/securevaluev1beta1"
	teamexternalgroup "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/enterprise/teamexternalgroup"
	collector "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/fleetmanagement/collector"
	pipeline "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/fleetmanagement/pipeline"
	app "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/frontendobservability/app"
	customfield "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/incident/customfield"
	roleincident "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/incident/role"
	severity "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/incident/severity"
	installation "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/k6/installation"
	loadtest "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/k6/loadtest"
	project "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/k6/project"
	projectallowedloadzones "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/k6/projectallowedloadzones"
	projectlimits "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/k6/projectlimits"
	schedule "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/k6/schedule"
	alert "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/ml/alert"
	holiday "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/ml/holiday"
	job "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/ml/job"
	outlierdetector "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/ml/outlierdetector"
	escalation "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oncall/escalation"
	escalationchain "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oncall/escalationchain"
	integration "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oncall/integration"
	oncallshift "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oncall/oncallshift"
	outgoingwebhook "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oncall/outgoingwebhook"
	route "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oncall/route"
	scheduleoncall "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oncall/schedule"
	teamaccessmanagement "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oncall/teamaccessmanagement"
	teamhours "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oncall/teamhours"
	usernotificationrule "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oncall/usernotificationrule"
	annotation "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/annotation"
	connectionv0alpha1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/connectionv0alpha1"
	dashboard "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/dashboard"
	dashboardpermission "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/dashboardpermission"
	dashboardpermissionitem "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/dashboardpermissionitem"
	dashboardpublic "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/dashboardpublic"
	dashboardv1beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/dashboardv1beta1"
	dashboardv2 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/dashboardv2"
	dashboardv2beta1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/dashboardv2beta1"
	datasource "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/datasource"
	datasourceconfig "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/datasourceconfig"
	folder "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/folder"
	folderowner "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/folderowner"
	folderpermission "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/folderpermission"
	folderpermissionitem "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/folderpermissionitem"
	librarypanel "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/librarypanel"
	organization "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/organization"
	organizationpreferences "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/organizationpreferences"
	playlist "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/playlist"
	playlistv0alpha1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/playlistv0alpha1"
	playlistv1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/playlistv1"
	queryv1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/queryv1"
	repositoryv0alpha1 "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/repositoryv0alpha1"
	resource "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/resource"
	serviceaccount "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/serviceaccount"
	serviceaccountpermission "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/serviceaccountpermission"
	serviceaccountpermissionitem "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/serviceaccountpermissionitem"
	serviceaccountrotatingtoken "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/serviceaccountrotatingtoken"
	serviceaccounttoken "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/serviceaccounttoken"
	ssosettings "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/ssosettings"
	team "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/team"
	user "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/oss/user"
	providerconfig "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/providerconfig"
	slo "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/slo/slo"
	check "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/sm/check"
	checkalerts "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/sm/checkalerts"
	installationsm "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/sm/installation"
	probe "github.com/grafana/crossplane-provider-grafana/v2/internal/controller/cluster/sm/probe"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		policy.Setup,
		collection.Setup,
		evaluationrule.Setup,
		evaluator.Setup,
		hookrule.Setup,
		ruleaction.Setup,
		alertenrichmentv1beta1.Setup,
		alertrulev0alpha1.Setup,
		alertrulev1beta1.Setup,
		contactpoint.Setup,
		inhibitionrulev1beta1.Setup,
		messagetemplate.Setup,
		mutetiming.Setup,
		notificationpolicy.Setup,
		receiverv1beta1.Setup,
		recordingrulev0alpha1.Setup,
		recordingrulev1beta1.Setup,
		routingtreev1beta1.Setup,
		rulegroup.Setup,
		rulesequencev0alpha1.Setup,
		rulesequencev1beta1.Setup,
		templategroupv1beta1.Setup,
		timeintervalv1beta1.Setup,
		custommodelrules.Setup,
		logconfig.Setup,
		notificationalertsconfig.Setup,
		profileconfig.Setup,
		promrulefile.Setup,
		stack.Setup,
		suppressedassertionsconfig.Setup,
		thresholds.Setup,
		traceconfig.Setup,
		automation.Setup,
		mcpserver.Setup,
		quickstart.Setup,
		rule.Setup,
		skill.Setup,
		termsacceptance.Setup,
		watcher.Setup,
		watchercalibration.Setup,
		accesspolicy.Setup,
		accesspolicyrotatingtoken.Setup,
		accesspolicytoken.Setup,
		appo11yconfigv1alpha1.Setup,
		componentv1alpha1.Setup,
		dbo11yconfigv1alpha1.Setup,
		k8so11yconfigv1alpha1.Setup,
		orgmember.Setup,
		plugininstallation.Setup,
		privatedatasourceconnectnetwork.Setup,
		privatedatasourceconnectnetworktoken.Setup,
		stackcloud.Setup,
		stackserviceaccount.Setup,
		stackserviceaccountrotatingtoken.Setup,
		stackserviceaccounttoken.Setup,
		cloudintegration.Setup,
		awsaccount.Setup,
		awscloudwatchscrapejob.Setup,
		awsresourcemetadatascrapejob.Setup,
		azurecredential.Setup,
		metricsendpointscrapejob.Setup,
		datasourcecacheconfig.Setup,
		datasourceconfiglbacrules.Setup,
		datasourcepermission.Setup,
		datasourcepermissionitem.Setup,
		keeperactivationv1beta1.Setup,
		keeperv1beta1.Setup,
		report.Setup,
		role.Setup,
		roleassignment.Setup,
		roleassignmentitem.Setup,
		scimconfig.Setup,
		securevaluev1beta1.Setup,
		teamexternalgroup.Setup,
		collector.Setup,
		pipeline.Setup,
		app.Setup,
		customfield.Setup,
		roleincident.Setup,
		severity.Setup,
		installation.Setup,
		loadtest.Setup,
		project.Setup,
		projectallowedloadzones.Setup,
		projectlimits.Setup,
		schedule.Setup,
		alert.Setup,
		holiday.Setup,
		job.Setup,
		outlierdetector.Setup,
		escalation.Setup,
		escalationchain.Setup,
		integration.Setup,
		oncallshift.Setup,
		outgoingwebhook.Setup,
		route.Setup,
		scheduleoncall.Setup,
		teamaccessmanagement.Setup,
		teamhours.Setup,
		usernotificationrule.Setup,
		annotation.Setup,
		connectionv0alpha1.Setup,
		dashboard.Setup,
		dashboardpermission.Setup,
		dashboardpermissionitem.Setup,
		dashboardpublic.Setup,
		dashboardv1beta1.Setup,
		dashboardv2.Setup,
		dashboardv2beta1.Setup,
		datasource.Setup,
		datasourceconfig.Setup,
		folder.Setup,
		folderowner.Setup,
		folderpermission.Setup,
		folderpermissionitem.Setup,
		librarypanel.Setup,
		organization.Setup,
		organizationpreferences.Setup,
		playlist.Setup,
		playlistv0alpha1.Setup,
		playlistv1.Setup,
		queryv1.Setup,
		repositoryv0alpha1.Setup,
		resource.Setup,
		serviceaccount.Setup,
		serviceaccountpermission.Setup,
		serviceaccountpermissionitem.Setup,
		serviceaccountrotatingtoken.Setup,
		serviceaccounttoken.Setup,
		ssosettings.Setup,
		team.Setup,
		user.Setup,
		providerconfig.Setup,
		slo.Setup,
		check.Setup,
		checkalerts.Setup,
		installationsm.Setup,
		probe.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		policy.SetupGated,
		collection.SetupGated,
		evaluationrule.SetupGated,
		evaluator.SetupGated,
		hookrule.SetupGated,
		ruleaction.SetupGated,
		alertenrichmentv1beta1.SetupGated,
		alertrulev0alpha1.SetupGated,
		alertrulev1beta1.SetupGated,
		contactpoint.SetupGated,
		inhibitionrulev1beta1.SetupGated,
		messagetemplate.SetupGated,
		mutetiming.SetupGated,
		notificationpolicy.SetupGated,
		receiverv1beta1.SetupGated,
		recordingrulev0alpha1.SetupGated,
		recordingrulev1beta1.SetupGated,
		routingtreev1beta1.SetupGated,
		rulegroup.SetupGated,
		rulesequencev0alpha1.SetupGated,
		rulesequencev1beta1.SetupGated,
		templategroupv1beta1.SetupGated,
		timeintervalv1beta1.SetupGated,
		custommodelrules.SetupGated,
		logconfig.SetupGated,
		notificationalertsconfig.SetupGated,
		profileconfig.SetupGated,
		promrulefile.SetupGated,
		stack.SetupGated,
		suppressedassertionsconfig.SetupGated,
		thresholds.SetupGated,
		traceconfig.SetupGated,
		automation.SetupGated,
		mcpserver.SetupGated,
		quickstart.SetupGated,
		rule.SetupGated,
		skill.SetupGated,
		termsacceptance.SetupGated,
		watcher.SetupGated,
		watchercalibration.SetupGated,
		accesspolicy.SetupGated,
		accesspolicyrotatingtoken.SetupGated,
		accesspolicytoken.SetupGated,
		appo11yconfigv1alpha1.SetupGated,
		componentv1alpha1.SetupGated,
		dbo11yconfigv1alpha1.SetupGated,
		k8so11yconfigv1alpha1.SetupGated,
		orgmember.SetupGated,
		plugininstallation.SetupGated,
		privatedatasourceconnectnetwork.SetupGated,
		privatedatasourceconnectnetworktoken.SetupGated,
		stackcloud.SetupGated,
		stackserviceaccount.SetupGated,
		stackserviceaccountrotatingtoken.SetupGated,
		stackserviceaccounttoken.SetupGated,
		cloudintegration.SetupGated,
		awsaccount.SetupGated,
		awscloudwatchscrapejob.SetupGated,
		awsresourcemetadatascrapejob.SetupGated,
		azurecredential.SetupGated,
		metricsendpointscrapejob.SetupGated,
		datasourcecacheconfig.SetupGated,
		datasourceconfiglbacrules.SetupGated,
		datasourcepermission.SetupGated,
		datasourcepermissionitem.SetupGated,
		keeperactivationv1beta1.SetupGated,
		keeperv1beta1.SetupGated,
		report.SetupGated,
		role.SetupGated,
		roleassignment.SetupGated,
		roleassignmentitem.SetupGated,
		scimconfig.SetupGated,
		securevaluev1beta1.SetupGated,
		teamexternalgroup.SetupGated,
		collector.SetupGated,
		pipeline.SetupGated,
		app.SetupGated,
		customfield.SetupGated,
		roleincident.SetupGated,
		severity.SetupGated,
		installation.SetupGated,
		loadtest.SetupGated,
		project.SetupGated,
		projectallowedloadzones.SetupGated,
		projectlimits.SetupGated,
		schedule.SetupGated,
		alert.SetupGated,
		holiday.SetupGated,
		job.SetupGated,
		outlierdetector.SetupGated,
		escalation.SetupGated,
		escalationchain.SetupGated,
		integration.SetupGated,
		oncallshift.SetupGated,
		outgoingwebhook.SetupGated,
		route.SetupGated,
		scheduleoncall.SetupGated,
		teamaccessmanagement.SetupGated,
		teamhours.SetupGated,
		usernotificationrule.SetupGated,
		annotation.SetupGated,
		connectionv0alpha1.SetupGated,
		dashboard.SetupGated,
		dashboardpermission.SetupGated,
		dashboardpermissionitem.SetupGated,
		dashboardpublic.SetupGated,
		dashboardv1beta1.SetupGated,
		dashboardv2.SetupGated,
		dashboardv2beta1.SetupGated,
		datasource.SetupGated,
		datasourceconfig.SetupGated,
		folder.SetupGated,
		folderowner.SetupGated,
		folderpermission.SetupGated,
		folderpermissionitem.SetupGated,
		librarypanel.SetupGated,
		organization.SetupGated,
		organizationpreferences.SetupGated,
		playlist.SetupGated,
		playlistv0alpha1.SetupGated,
		playlistv1.SetupGated,
		queryv1.SetupGated,
		repositoryv0alpha1.SetupGated,
		resource.SetupGated,
		serviceaccount.SetupGated,
		serviceaccountpermission.SetupGated,
		serviceaccountpermissionitem.SetupGated,
		serviceaccountrotatingtoken.SetupGated,
		serviceaccounttoken.SetupGated,
		ssosettings.SetupGated,
		team.SetupGated,
		user.SetupGated,
		providerconfig.SetupGated,
		slo.SetupGated,
		check.SetupGated,
		checkalerts.SetupGated,
		installationsm.SetupGated,
		probe.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		policy.SetupWebhookWithManager,
		collection.SetupWebhookWithManager,
		evaluationrule.SetupWebhookWithManager,
		evaluator.SetupWebhookWithManager,
		hookrule.SetupWebhookWithManager,
		ruleaction.SetupWebhookWithManager,
		alertenrichmentv1beta1.SetupWebhookWithManager,
		alertrulev0alpha1.SetupWebhookWithManager,
		alertrulev1beta1.SetupWebhookWithManager,
		contactpoint.SetupWebhookWithManager,
		inhibitionrulev1beta1.SetupWebhookWithManager,
		messagetemplate.SetupWebhookWithManager,
		mutetiming.SetupWebhookWithManager,
		notificationpolicy.SetupWebhookWithManager,
		receiverv1beta1.SetupWebhookWithManager,
		recordingrulev0alpha1.SetupWebhookWithManager,
		recordingrulev1beta1.SetupWebhookWithManager,
		routingtreev1beta1.SetupWebhookWithManager,
		rulegroup.SetupWebhookWithManager,
		rulesequencev0alpha1.SetupWebhookWithManager,
		rulesequencev1beta1.SetupWebhookWithManager,
		templategroupv1beta1.SetupWebhookWithManager,
		timeintervalv1beta1.SetupWebhookWithManager,
		custommodelrules.SetupWebhookWithManager,
		logconfig.SetupWebhookWithManager,
		notificationalertsconfig.SetupWebhookWithManager,
		profileconfig.SetupWebhookWithManager,
		promrulefile.SetupWebhookWithManager,
		stack.SetupWebhookWithManager,
		suppressedassertionsconfig.SetupWebhookWithManager,
		thresholds.SetupWebhookWithManager,
		traceconfig.SetupWebhookWithManager,
		automation.SetupWebhookWithManager,
		mcpserver.SetupWebhookWithManager,
		quickstart.SetupWebhookWithManager,
		rule.SetupWebhookWithManager,
		skill.SetupWebhookWithManager,
		termsacceptance.SetupWebhookWithManager,
		watcher.SetupWebhookWithManager,
		watchercalibration.SetupWebhookWithManager,
		accesspolicy.SetupWebhookWithManager,
		accesspolicyrotatingtoken.SetupWebhookWithManager,
		accesspolicytoken.SetupWebhookWithManager,
		appo11yconfigv1alpha1.SetupWebhookWithManager,
		componentv1alpha1.SetupWebhookWithManager,
		dbo11yconfigv1alpha1.SetupWebhookWithManager,
		k8so11yconfigv1alpha1.SetupWebhookWithManager,
		orgmember.SetupWebhookWithManager,
		plugininstallation.SetupWebhookWithManager,
		privatedatasourceconnectnetwork.SetupWebhookWithManager,
		privatedatasourceconnectnetworktoken.SetupWebhookWithManager,
		stackcloud.SetupWebhookWithManager,
		stackserviceaccount.SetupWebhookWithManager,
		stackserviceaccountrotatingtoken.SetupWebhookWithManager,
		stackserviceaccounttoken.SetupWebhookWithManager,
		cloudintegration.SetupWebhookWithManager,
		awsaccount.SetupWebhookWithManager,
		awscloudwatchscrapejob.SetupWebhookWithManager,
		awsresourcemetadatascrapejob.SetupWebhookWithManager,
		azurecredential.SetupWebhookWithManager,
		metricsendpointscrapejob.SetupWebhookWithManager,
		datasourcecacheconfig.SetupWebhookWithManager,
		datasourceconfiglbacrules.SetupWebhookWithManager,
		datasourcepermission.SetupWebhookWithManager,
		datasourcepermissionitem.SetupWebhookWithManager,
		keeperactivationv1beta1.SetupWebhookWithManager,
		keeperv1beta1.SetupWebhookWithManager,
		report.SetupWebhookWithManager,
		role.SetupWebhookWithManager,
		roleassignment.SetupWebhookWithManager,
		roleassignmentitem.SetupWebhookWithManager,
		scimconfig.SetupWebhookWithManager,
		securevaluev1beta1.SetupWebhookWithManager,
		teamexternalgroup.SetupWebhookWithManager,
		collector.SetupWebhookWithManager,
		pipeline.SetupWebhookWithManager,
		app.SetupWebhookWithManager,
		customfield.SetupWebhookWithManager,
		roleincident.SetupWebhookWithManager,
		severity.SetupWebhookWithManager,
		installation.SetupWebhookWithManager,
		loadtest.SetupWebhookWithManager,
		project.SetupWebhookWithManager,
		projectallowedloadzones.SetupWebhookWithManager,
		projectlimits.SetupWebhookWithManager,
		schedule.SetupWebhookWithManager,
		alert.SetupWebhookWithManager,
		holiday.SetupWebhookWithManager,
		job.SetupWebhookWithManager,
		outlierdetector.SetupWebhookWithManager,
		escalation.SetupWebhookWithManager,
		escalationchain.SetupWebhookWithManager,
		integration.SetupWebhookWithManager,
		oncallshift.SetupWebhookWithManager,
		outgoingwebhook.SetupWebhookWithManager,
		route.SetupWebhookWithManager,
		scheduleoncall.SetupWebhookWithManager,
		teamaccessmanagement.SetupWebhookWithManager,
		teamhours.SetupWebhookWithManager,
		usernotificationrule.SetupWebhookWithManager,
		annotation.SetupWebhookWithManager,
		connectionv0alpha1.SetupWebhookWithManager,
		dashboard.SetupWebhookWithManager,
		dashboardpermission.SetupWebhookWithManager,
		dashboardpermissionitem.SetupWebhookWithManager,
		dashboardpublic.SetupWebhookWithManager,
		dashboardv1beta1.SetupWebhookWithManager,
		dashboardv2.SetupWebhookWithManager,
		dashboardv2beta1.SetupWebhookWithManager,
		datasource.SetupWebhookWithManager,
		datasourceconfig.SetupWebhookWithManager,
		folder.SetupWebhookWithManager,
		folderowner.SetupWebhookWithManager,
		folderpermission.SetupWebhookWithManager,
		folderpermissionitem.SetupWebhookWithManager,
		librarypanel.SetupWebhookWithManager,
		organization.SetupWebhookWithManager,
		organizationpreferences.SetupWebhookWithManager,
		playlist.SetupWebhookWithManager,
		playlistv0alpha1.SetupWebhookWithManager,
		playlistv1.SetupWebhookWithManager,
		queryv1.SetupWebhookWithManager,
		repositoryv0alpha1.SetupWebhookWithManager,
		resource.SetupWebhookWithManager,
		serviceaccount.SetupWebhookWithManager,
		serviceaccountpermission.SetupWebhookWithManager,
		serviceaccountpermissionitem.SetupWebhookWithManager,
		serviceaccountrotatingtoken.SetupWebhookWithManager,
		serviceaccounttoken.SetupWebhookWithManager,
		ssosettings.SetupWebhookWithManager,
		team.SetupWebhookWithManager,
		user.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		slo.SetupWebhookWithManager,
		check.SetupWebhookWithManager,
		checkalerts.SetupWebhookWithManager,
		installationsm.SetupWebhookWithManager,
		probe.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
