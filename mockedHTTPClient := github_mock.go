mockedHTTPClient := github_mock.NewMockedHTTPClient(
    // force push 场景会走这个路径（prev == "" 时用 GetCommit）
    github_mock.WithRequestMatch(
        github_mock.GetReposCommitsByOwnerByRepoByRef,
        github.RepositoryCommit{
            Files: []*github.CommitFile{
                {Filename: github.Ptr("README.md")},
                {Filename: github.Ptr("main.go")},
            },
        },
    ),
    // 普通 push 场景走这个路径（prev != "" 时用 CompareCommits）
    github_mock.WithRequestMatch(
        github_mock.GetReposCompareByOwnerByRepoByBasehead,
        github.CommitsComparison{
            Files: []*github.CommitFile{
                {Filename: github.Ptr("main.go")},
            },
        },
    ),
    // PR 场景
    github_mock.WithRequestMatch(
        github_mock.GetReposPullsFilesByOwnerByRepoByPullNumber,
        []*github.CommitFile{
            {Filename: github.Ptr("README.md")},
            {Filename: github.Ptr("main.go")},
        },
    ),
)