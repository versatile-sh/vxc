package telemetry

// CIEnv returns the CI provider and run identity found in the environment, empty outside CI.
func CIEnv(getenv func(string) string) map[string]string {
	out := map[string]string{}
	set := func(k, v string) {
		if v != "" {
			out[k] = v
		}
	}
	switch {
	case getenv("GITHUB_ACTIONS") != "":
		set("provider", "github")
		set("repository", getenv("GITHUB_REPOSITORY"))
		set("run_id", getenv("GITHUB_RUN_ID"))
		set("job", getenv("GITHUB_JOB"))
		set("ref", getenv("GITHUB_REF"))
		set("revision", getenv("GITHUB_SHA"))
	case getenv("GITLAB_CI") != "":
		set("provider", "gitlab")
		set("repository", getenv("CI_PROJECT_PATH"))
		set("run_id", getenv("CI_PIPELINE_ID"))
		set("job", getenv("CI_JOB_NAME"))
		set("ref", getenv("CI_COMMIT_REF_NAME"))
		set("revision", getenv("CI_COMMIT_SHA"))
	case getenv("JENKINS_URL") != "":
		set("provider", "jenkins")
		set("run_id", getenv("BUILD_ID"))
		set("job", getenv("JOB_NAME"))
		set("revision", getenv("GIT_COMMIT"))
	case getenv("CIRCLECI") != "":
		set("provider", "circleci")
		set("repository", getenv("CIRCLE_PROJECT_REPONAME"))
		set("run_id", getenv("CIRCLE_WORKFLOW_ID"))
		set("job", getenv("CIRCLE_JOB"))
		set("revision", getenv("CIRCLE_SHA1"))
	case getenv("BUILDKITE") != "":
		set("provider", "buildkite")
		set("run_id", getenv("BUILDKITE_BUILD_ID"))
		set("job", getenv("BUILDKITE_LABEL"))
		set("revision", getenv("BUILDKITE_COMMIT"))
	case getenv("CI") != "":
		set("provider", "ci")
	}
	return out
}

// RunnerEnv returns the runner name the CI provider reports, empty outside CI.
// A self-hosted runner's name can be its host name.
func RunnerEnv(getenv func(string) string) string {
	switch {
	case getenv("GITHUB_ACTIONS") != "":
		if n := getenv("RUNNER_NAME"); n != "" {
			return n
		}
		return getenv("RUNNER_OS")
	case getenv("GITLAB_CI") != "":
		return getenv("CI_RUNNER_DESCRIPTION")
	}
	return ""
}
