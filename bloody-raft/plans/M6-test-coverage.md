# M6 upstream test coverage

Pinned upstream: etcd/raft `v3.7.0`, commit `b867cf13f6bc0dae21204302df97bc2355c3af55`.

## Result

- **159 upstream test functions reviewed and mapped; no omissions.**
- The mappings reference **152 Blood test functions**: 151 added for this M6 coverage slice and 1 pre-existing focused test.
- Six upstream pairs share table-driven Blood tests: quorum-active/quorum-lost stepdown in `raft_test.go`, and five role pairs in `raft_paper_test.go`. The empty-payload assertion from `TestPayloadSizeOfEmptyEntry` is also retained in the uncommitted-entry-limit test. All cases and assertions are retained.
- `TestStepIgnoreOldTermMsg` verifies the same observable behavior through static role dispatch; Blood does not store Go-style step function fields. Go panics are asserted as typed Blood failures.

| Upstream file | Functions | Disposition |
| --- | ---: | --- |
| `raft_test.go` | 118 | Fully mapped below |
| `raft_paper_test.go` | 26 | Fully mapped below |
| `raft_snap_test.go` | 5 | Fully mapped below |
| `raft_flow_control_test.go` | 3 | Fully mapped below |
| `util_test.go` | 5 | Fully mapped below |
| `node_test.go` | 2 of 22 | `TestSoftStateEqual` and `TestIsHardStateEqual` mapped; the other 20 require the deferred asynchronous Node |
| `log_test.go`, `log_unstable_test.go`, `storage_test.go`, `types_test.go` | 40 | Previously ported in M1–M4 |
| `rawnode_test.go`, `interaction_test.go` | 13 | Explicitly assigned to M7 |
| `node_test.go` remaining 20, `node_bench_test.go` | 20 | Asynchronous Node deferred under D1; no coverage claimed |
| `diff_test.go`, `example_test.go`, `node_util_test.go` | 0 | No upstream `Test...` functions |

The mapping was checked mechanically against upstream `func Test...` declarations and Blood `test "..."` declarations.

## raft_test.go

| Upstream function | Blood test | Blood file |
| --- | --- | --- |
| `TestProgressLeader` | `M6 core progress leader advances after self acknowledgements` | `raft/raft_limit_tests.blood` |
| `TestProgressResumeByHeartbeatResp` | `M6 core progress resumes by heartbeat response` | `raft/raft_limit_tests.blood` |
| `TestProgressPaused` | `M6 core progress paused coalesces probe append` | `raft/raft_limit_tests.blood` |
| `TestProgressFlowControl` | `M6 core progress flow control honors message and byte limits` | `raft/raft_limit_tests.blood` |
| `TestUncommittedEntryLimit` | `M6 core uncommitted entry limit` | `raft/raft_limit_tests.blood` |
| `TestLeaderElection` | `M6 core leader election` | `raft/raft_election_tests.blood` |
| `TestLeaderElectionPreVote` | `M6 core leader election pre-vote` | `raft/raft_election_tests.blood` |
| `TestLearnerElectionTimeout` | `M6 core learner election timeout does not start an election` | `raft/raft_learner_tests.blood` |
| `TestLearnerPromotion` | `M6 core learner promotion allows a later election` | `raft/raft_learner_tests.blood` |
| `TestLearnerCanVote` | `M6 core learner can vote` | `raft/raft_learner_tests.blood` |
| `TestLeaderCycle` | `M6 core leader cycle` | `raft/raft_election_tests.blood` |
| `TestLeaderCyclePreVote` | `M6 core leader cycle pre-vote` | `raft/raft_election_tests.blood` |
| `TestLeaderElectionOverwriteNewerLogs` | `M6 core leader election overwrites newer logs` | `raft/raft_election_tests.blood` |
| `TestLeaderElectionOverwriteNewerLogsPreVote` | `M6 core leader election overwrites newer logs pre-vote` | `raft/raft_election_tests.blood` |
| `TestVoteFromAnyState` | `M6 core vote from any state` | `raft/raft_election_tests.blood` |
| `TestPreVoteFromAnyState` | `M6 core pre-vote from any state` | `raft/raft_election_tests.blood` |
| `TestLogReplication` | `M6 core log replication` | `raft/raft_replication_tests.blood` |
| `TestLearnerLogReplication` | `M6 core learner log replication` | `raft/raft_learner_tests.blood` |
| `TestSingleNodeCommit` | `M6 core single node commit` | `raft/raft_replication_tests.blood` |
| `TestCannotCommitWithoutNewTermEntry` | `M6 core cannot commit without new term entry` | `raft/raft_replication_tests.blood` |
| `TestCommitWithoutNewTermEntry` | `M6 core commit without new term entry` | `raft/raft_replication_tests.blood` |
| `TestDuelingCandidates` | `M6 core dueling candidates` | `raft/raft_replication_tests.blood` |
| `TestDuelingPreCandidates` | `M6 core dueling pre-candidates` | `raft/raft_replication_tests.blood` |
| `TestCandidateConcede` | `M6 core candidate concedes to an established leader` | `raft/raft_replication_tests.blood` |
| `TestSingleNodeCandidate` | `M6 core single node candidate` | `raft/raft_replication_tests.blood` |
| `TestSingleNodePreCandidate` | `M6 core single node pre-candidate` | `raft/raft_replication_tests.blood` |
| `TestOldMessages` | `M6 core old messages are ignored` | `raft/raft_replication_tests.blood` |
| `TestProposal` | `M6 core proposal` | `raft/raft_proposal_tests.blood` |
| `TestProposalByProxy` | `M6 core proposal by proxy` | `raft/raft_proposal_tests.blood` |
| `TestCommit` | `M6 core commit matches every upstream quorum case` | `raft/raft_proposal_tests.blood` |
| `TestPastElectionTimeout` | `M6 core past election timeout probabilities` | `raft/raft_proposal_tests.blood` |
| `TestStepIgnoreOldTermMsg` | `M6 core step ignores old term messages` | `raft/raft_proposal_tests.blood` |
| `TestHandleMsgApp` | `M6 core handle msg app matches every upstream case` | `raft/raft_handler_tests.blood` |
| `TestHandleHeartbeat` | `M6 core handle heartbeat never decreases commit` | `raft/raft_handler_tests.blood` |
| `TestHandleHeartbeatResp` | `M6 core handle heartbeat response resends appends until acknowledged` | `raft/raft_handler_tests.blood` |
| `TestRaftFreesReadOnlyMem` | `M6 core confirmed read requests are released` | `raft/raft_handler_tests.blood` |
| `TestMsgAppRespWaitReset` | `M6 core append response resets probe wait` | `raft/raft_handler_tests.blood` |
| `TestRecvMsgVote` | `M6 core receive vote` | `raft/raft_vote_state_tests.blood` |
| `TestRecvMsgPreVote` | `M6 core receive pre-vote` | `raft/raft_vote_state_tests.blood` |
| `TestStateTransition` | `M6 core state transitions` | `raft/raft_vote_state_tests.blood` |
| `TestAllServerStepdown` | `M6 core all servers step down` | `raft/raft_vote_state_tests.blood` |
| `TestCandidateResetTermMsgHeartbeat` | `M6 core candidate resets term on heartbeat` | `raft/raft_vote_state_tests.blood` |
| `TestCandidateResetTermMsgApp` | `M6 core candidate resets term on append` | `raft/raft_vote_state_tests.blood` |
| `TestCandidateSelfVoteAfterLostElection` | `M6 core candidate self-vote after lost election` | `raft/raft_vote_state_tests.blood` |
| `TestCandidateSelfVoteAfterLostElectionPreVote` | `M6 core candidate self-vote after lost election pre-vote` | `raft/raft_vote_state_tests.blood` |
| `TestCandidateDeliversPreCandidateSelfVoteAfterBecomingCandidate` | `M6 core delayed pre-candidate self-vote after becoming candidate` | `raft/raft_vote_state_tests.blood` |
| `TestLeaderMsgAppSelfAckAfterTermChange` | `M6 core leader self-ack after term change is ignored` | `raft/raft_vote_state_tests.blood` |
| `TestLeaderStepdownWhenQuorumActive` | `M6 core leader steps down only when quorum is lost` | `raft/raft_check_quorum_tests.blood` |
| `TestLeaderStepdownWhenQuorumLost` | `M6 core leader steps down only when quorum is lost` | `raft/raft_check_quorum_tests.blood` |
| `TestLeaderSupersedingWithCheckQuorum` | `M6 core leader superseding with check quorum` | `raft/raft_check_quorum_tests.blood` |
| `TestLeaderElectionWithCheckQuorum` | `M6 core leader election with check quorum` | `raft/raft_check_quorum_tests.blood` |
| `TestFreeStuckCandidateWithCheckQuorum` | `M6 core higher term frees stuck candidate with check quorum` | `raft/raft_check_quorum_tests.blood` |
| `TestNonPromotableVoterWithCheckQuorum` | `M6 core non-promotable voter with check quorum` | `raft/raft_check_quorum_tests.blood` |
| `TestDisruptiveFollower` | `M6 core disruptive follower forces leader step down` | `raft/raft_check_quorum_tests.blood` |
| `TestDisruptiveFollowerPreVote` | `M6 core disruptive follower pre-vote does not force step down` | `raft/raft_check_quorum_tests.blood` |
| `TestReadOnlyOptionSafe` | `M6 core read only option safe` | `raft/raft_read_only_tests.blood` |
| `TestReadOnlyWithLearner` | `M6 core read only with learner` | `raft/raft_read_only_tests.blood` |
| `TestReadOnlyOptionLease` | `M6 core read only option lease` | `raft/raft_read_only_tests.blood` |
| `TestReadOnlyForNewLeader` | `M6 core read only for new leader waits for current term commit` | `raft/raft_read_only_tests.blood` |
| `TestReadOnlyDuplicateRequest` | `M6 core duplicate read only requests preserve linearizable indexes` | `raft/raft_read_only_tests.blood` |
| `TestLeaderAppResp` | `M6 core leader append responses update progress and messages` | `raft/raft_progress_tests.blood` |
| `TestBcastBeat` | `M6 core broadcast beat sends empty heartbeats with progress commits` | `raft/raft_progress_tests.blood` |
| `TestRecvMsgBeat` | `M6 core receive beat only broadcasts for leaders` | `raft/raft_progress_tests.blood` |
| `TestLeaderIncreaseNext` | `M6 core leader increases next only in replicate state` | `raft/raft_progress_tests.blood` |
| `TestSendAppendForProgressProbe` | `M6 core send append for progress probe` | `raft/raft_progress_tests.blood` |
| `TestSendAppendForProgressReplicate` | `M6 core send append for progress replicate` | `raft/raft_progress_tests.blood` |
| `TestSendAppendForProgressSnapshot` | `M6 core send append for progress snapshot` | `raft/raft_progress_tests.blood` |
| `TestRecvMsgUnreachable` | `M6 core receive unreachable moves replicate progress to probe` | `raft/raft_progress_tests.blood` |
| `TestRestore` | `M6 core restore` | `raft/raft_restore_tests.blood` |
| `TestRestoreWithLearner` | `M6 core restore with learner` | `raft/raft_restore_tests.blood` |
| `TestRestoreWithVotersOutgoing` | `M6 core restore with outgoing voters` | `raft/raft_restore_tests.blood` |
| `TestRestoreVoterToLearner` | `M6 core restore demotes voter to learner` | `raft/raft_restore_tests.blood` |
| `TestRestoreLearnerPromotion` | `M6 core restore promotes learner` | `raft/raft_restore_tests.blood` |
| `TestLearnerReceiveSnapshot` | `M6 core learner receives snapshot` | `raft/raft_restore_tests.blood` |
| `TestRestoreIgnoreSnapshot` | `M6 core restore ignores old snapshot and fast forwards matching commit` | `raft/raft_restore_tests.blood` |
| `TestProvideSnap` | `M6 core provide snapshot` | `raft/raft_restore_tests.blood` |
| `TestIgnoreProvidingSnap` | `M6 core ignore providing snapshot to inactive peer` | `raft/raft_restore_tests.blood` |
| `TestRestoreFromSnapMsg` | `M6 core restore from snapshot message` | `raft/raft_restore_tests.blood` |
| `TestSlowNodeRestore` | `M6 core slow node restore` | `raft/raft_restore_tests.blood` |
| `TestStepConfig` | `M6 core step config sets pending conf index` | `raft/raft_membership_tests.blood` |
| `TestStepIgnoreConfig` | `M6 core step ignores second pending config` | `raft/raft_membership_tests.blood` |
| `TestNewLeaderPendingConfig` | `M6 core new leader pending config uses uncommitted index` | `raft/raft_membership_tests.blood` |
| `TestAddNode` | `M6 core add node` | `raft/raft_membership_tests.blood` |
| `TestAddLearner` | `M6 core add learner promote and demote` | `raft/raft_membership_tests.blood` |
| `TestAddNodeCheckQuorum` | `M6 core add node check quorum does not trigger immediate election` | `raft/raft_membership_tests.blood` |
| `TestRemoveNode` | `M6 core remove node` | `raft/raft_membership_tests.blood` |
| `TestRemoveLearner` | `M6 core remove learner` | `raft/raft_membership_tests.blood` |
| `TestPromotable` | `M6 core promotable` | `raft/raft_membership_tests.blood` |
| `TestRaftNodes` | `M6 core raft nodes are sorted` | `raft/raft_membership_tests.blood` |
| `TestCampaignWhileLeader` | `M6 core campaign while leader` | `raft/raft_membership_tests.blood` |
| `TestPreCampaignWhileLeader` | `M6 core pre-campaign while leader` | `raft/raft_membership_tests.blood` |
| `TestCommitAfterRemoveNode` | `M6 core commit after remove node reduces quorum` | `raft/raft_membership_tests.blood` |
| `TestLeaderTransferToUpToDateNode` | `M6 core leader transfer to up-to-date node` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferToUpToDateNodeFromFollower` | `M6 core leader transfer to up-to-date node from follower` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferWithCheckQuorum` | `M6 core leader transfer with check quorum` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferToSlowFollower` | `M6 core leader transfer to slow follower` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferAfterSnapshot` | `M6 core leader transfer after snapshot` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferToSelf` | `M6 core leader transfer to self` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferToNonExistingNode` | `M6 core leader transfer to nonexistent node` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferTimeout` | `M6 core leader transfer timeout` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferIgnoreProposal` | `M6 core leader transfer drops proposals` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferReceiveHigherTermVote` | `M6 core leader transfer receives higher term vote` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferRemoveNode` | `M6 core leader transfer remove node` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferDemoteNode` | `M6 core leader transfer demote node` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferBack` | `M6 core leader transfer back to self` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferSecondTransferToAnotherNode` | `M6 core leader transfer second transfer to another node` | `raft/raft_transfer_tests.blood` |
| `TestLeaderTransferSecondTransferToSameNode` | `M6 core leader transfer second transfer to same node does not extend timeout` | `raft/raft_transfer_tests.blood` |
| `TestTransferNonMember` | `M6 core transfer nonmember remains follower` | `raft/raft_transfer_tests.blood` |
| `TestNodeWithSmallerTermCanCompleteElection` | `M6 core node with smaller term can complete election` | `raft/raft_prevote_tests.blood` |
| `TestPreVoteWithSplitVote` | `M6 core pre-vote with split vote` | `raft/raft_prevote_tests.blood` |
| `TestPreVoteWithCheckQuorum` | `M6 core pre-vote with check quorum` | `raft/raft_prevote_tests.blood` |
| `TestLearnerCampaign` | `M6 core learner cannot campaign` | `raft/raft_prevote_tests.blood` |
| `TestPreVoteMigrationCanCompleteElection` | `M6 core pre-vote migration can complete election` | `raft/raft_prevote_tests.blood` |
| `TestPreVoteMigrationWithFreeStuckPreCandidate` | `M6 core pre-vote migration frees stuck pre-candidate` | `raft/raft_prevote_tests.blood` |
| `TestConfChangeCheckBeforeCampaign` | `M6 core conf change check before campaign` | `raft/raft_prevote_tests.blood` |
| `TestConfChangeV2CheckBeforeCampaign` | `M6 core conf change v2 check before campaign` | `raft/raft_prevote_tests.blood` |
| `TestFastLogRejection` | `M6 core fast log rejection matches every upstream case` | `raft/raft_rejection_tests.blood` |
| `TestLogReplicationWithReorderedMessage` | `M6 core log replication with reordered messages` | `raft/raft_rejection_tests.blood` |

## raft_paper_test.go

| Upstream function | Blood test | Blood file |
| --- | --- | --- |
| `TestFollowerUpdateTermFromMessage` | `M6 paper servers update to a newer term and revert to follower` | `raft/raft_paper_tests.blood` |
| `TestCandidateUpdateTermFromMessage` | `M6 paper servers update to a newer term and revert to follower` | `raft/raft_paper_tests.blood` |
| `TestLeaderUpdateTermFromMessage` | `M6 paper servers update to a newer term and revert to follower` | `raft/raft_paper_tests.blood` |
| `TestRejectStaleTermMessage` | `M6 paper stale term messages are ignored` | `raft/raft_paper_tests.blood` |
| `TestStartAsFollower` | `M6 paper servers start as followers` | `raft/raft_paper_tests.blood` |
| `TestLeaderBcastBeat` | `M6 paper leader heartbeat tick broadcasts empty heartbeats` | `raft/raft_paper_tests.blood` |
| `TestFollowerStartElection` | `M6 paper followers and candidates start a new election after timeout` | `raft/raft_paper_tests.blood` |
| `TestCandidateStartNewElection` | `M6 paper followers and candidates start a new election after timeout` | `raft/raft_paper_tests.blood` |
| `TestLeaderElectionInOneRoundRPC` | `M6 paper one round of vote RPCs covers win loss and undecided outcomes` | `raft/raft_paper_tests.blood` |
| `TestFollowerVote` | `M6 paper followers vote at most once per term` | `raft/raft_paper_tests.blood` |
| `TestCandidateFallback` | `M6 paper candidates fall back when a leader append arrives` | `raft/raft_paper_tests.blood` |
| `TestFollowerElectionTimeoutRandomized` | `M6 paper follower and candidate election timeouts cover the full randomized range` | `raft/raft_paper_tests.blood` |
| `TestCandidateElectionTimeoutRandomized` | `M6 paper follower and candidate election timeouts cover the full randomized range` | `raft/raft_paper_tests.blood` |
| `TestFollowersElectionTimeoutNonconflict` | `M6 paper independent election timeouts have a bounded conflict rate` | `raft/raft_paper_tests.blood` |
| `TestCandidatesElectionTimeoutNonconflict` | `M6 paper independent election timeouts have a bounded conflict rate` | `raft/raft_paper_tests.blood` |
| `TestLeaderStartReplication` | `M6 paper leader appends and broadcasts client proposals` | `raft/raft_paper_tests.blood` |
| `TestLeaderCommitEntry` | `M6 paper leader commits replicated entries and advertises the commit` | `raft/raft_paper_tests.blood` |
| `TestLeaderAcknowledgeCommit` | `M6 paper leader acknowledges commit only after a majority accepts` | `raft/raft_paper_tests.blood` |
| `TestLeaderCommitPrecedingEntries` | `M6 paper leader commit includes all preceding entries` | `raft/raft_paper_tests.blood` |
| `TestFollowerCommitEntry` | `M6 paper follower commits entries in log order` | `raft/raft_paper_tests.blood` |
| `TestFollowerCheckMsgApp` | `M6 paper follower checks the previous index and term before appending` | `raft/raft_paper_tests.blood` |
| `TestFollowerAppendEntries` | `M6 paper follower truncates conflicts and appends only new entries` | `raft/raft_paper_tests.blood` |
| `TestLeaderSyncFollowerLog` | `M6 paper leader synchronizes divergent follower logs` | `raft/raft_paper_tests.blood` |
| `TestVoteRequest` | `M6 paper vote requests contain the candidate last log index and term` | `raft/raft_paper_tests.blood` |
| `TestVoter` | `M6 paper voters reject candidates with an older log` | `raft/raft_paper_tests.blood` |
| `TestLeaderOnlyCommitsLogFromCurrentTerm` | `M6 paper leader commits entries from the current term only` | `raft/raft_paper_tests.blood` |

## raft_snap_test.go

| Upstream function | Blood test | Blood file |
| --- | --- | --- |
| `TestSendingSnapshotSetPendingSnapshot` | `M6 snap sending snapshot sets pending snapshot` | `raft/raft_snap_tests.blood` |
| `TestPendingSnapshotPauseReplication` | `M6 snap pending snapshot pauses replication` | `raft/raft_snap_tests.blood` |
| `TestSnapshotFailure` | `M6 snap failure resumes probing at the previous next index` | `raft/raft_snap_tests.blood` |
| `TestSnapshotSucceed` | `M6 snap success resumes probing after the snapshot` | `raft/raft_snap_tests.blood` |
| `TestSnapshotAbort` | `M6 snap append response aborts pending snapshot` | `raft/raft_snap_tests.blood` |

## raft_flow_control_test.go

| Upstream function | Blood test | Blood file |
| --- | --- | --- |
| `TestMsgAppFlowControlFull` | `M6 flow msg app fills the window and then pauses` | `raft/raft_flow_control_tests.blood` |
| `TestMsgAppFlowControlMoveForward` | `M6 flow append responses move the window and stale responses do not` | `raft/raft_flow_control_tests.blood` |
| `TestMsgAppFlowControlRecvHeartbeat` | `M6 flow heartbeat responses emit empty appends while full` | `raft/raft_flow_control_tests.blood` |

## util_test.go

| Upstream function | Blood test | Blood file |
| --- | --- | --- |
| `TestDescribeEntry` | `M6 core describe entry uses default and custom formatters` | `raft/util_tests.blood` |
| `TestLimitSize` | `limit size returns the longest prefix and always at least one entry` | `raft/storage_tests.blood` |
| `TestIsLocalMsg` | `M6 core local message classification` | `raft/util_tests.blood` |
| `TestIsResponseMsg` | `M6 core response message classification` | `raft/util_tests.blood` |
| `TestPayloadSizeOfEmptyEntry` | `M6 core uncommitted entry limit` | `raft/raft_limit_tests.blood` |

## node_test.go (state equality only)

| Upstream function | Blood test | Blood file |
| --- | --- | --- |
| `TestSoftStateEqual` | `M6 core soft state equality` | `raft/util_tests.blood` |
| `TestIsHardStateEqual` | `M6 core hard state equality treats nil as empty` | `raft/util_tests.blood` |
