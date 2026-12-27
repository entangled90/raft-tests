# Product-specific targets for Camunda's zeebe-atomix-cluster (the Raft
# implementation behind Zeebe/Camunda 8), benchmarked via an echo service
# built on RaftPartition + ZeebeLogAppender. Provision the EC2 fleet first
# with the root Makefile (`make deploy` from the repo root); this Makefile
# only builds/pushes/runs against whatever that created.
-include ../.env
include ../common.mk

CLUSTER_PORT ?= 26502
CLIENT_PORT  ?= 8080

# Load generator flags -- see src/main/java/.../Loadgen.java and README.md.
# MODE=open (the default) emits at RATE on a fixed schedule and measures each
# request from its *scheduled* send time, so time spent waiting to send is charged
# to the system -- the rule that makes it immune to coordinated omission, and the
# only mode that can show the saturation knee. MODE=closed holds THREADS requests
# outstanding instead; it measures the service latency one well-behaved client
# sees and by construction cannot see the knee.
MODE       ?= open
THREADS    ?= 100
RATE       ?= 100000
BURST      ?= 1
MAX_INFLIGHT ?=
VALUE_SIZE ?= 64
WARMUP     ?= 10
MEASURE    ?= 30
DRAIN_TIMEOUT ?= 10
PACE       ?= spin
HDR_OUT    ?=

OPEN_FLAGS = $(if $(RATE),--rate $(RATE),) --burst $(BURST) \
             $(if $(MAX_INFLIGHT),--max_inflight $(MAX_INFLIGHT),)
HDR_FLAG   = $(if $(HDR_OUT),--hdr_out $(HDR_OUT),)
LOG_EACH_REQUEST ?= false
LOG_EACH_REQUEST_FLAG = $(if $(filter true,$(LOG_EACH_REQUEST)),--log_each_request,)

# JVM module flags required by the Zeebe journal (reflects into java.io for
# file descriptor lookup) and by agrona/kryo (Unsafe access).
JVM_OPENS = --add-opens java.base/java.io=ALL-UNNAMED \
            --add-opens java.base/java.util.zip=ALL-UNNAMED \
            --add-opens java.base/jdk.internal.misc=ALL-UNNAMED

JVM_OPTS ?= -Xms1G -Xmx1G -XX:+AlwaysPreTouch

# Raft tuning. Defaults match RaftPartitionConfig's own defaults (2.5s
# election timeout, 250ms heartbeat). Lowering the election timeout makes
# leader election faster but risks instability on shared boxes.
ELECTION_TIMEOUT_MS  ?= 2500
HEARTBEAT_INTERVAL_MS ?= 250

# Journal storage + durability. The flusher controls whether the leader fsyncs
# the journal on the commit path: "direct" (the library default) fsyncs every
# commit synchronously; "noop" disables fsync entirely (matches this repo's
# no-fsync baseline -- braft -raft_sync=false, Aeron sync.level=0); "delayed"
# batches fsync asynchronously off the commit path. See README.md.
FLUSHER          ?= direct
FLUSH_DELAY_MS   ?= 5
SEGMENT_SIZE_MB  ?= 32
FREE_DISK_SPACE_MB ?= 1024

NODE_DIR    = /data/camunda
CLIENT_DIR  = camunda
NODE_MAIN   = io.raftbench.camunda.CamundaNode
CLIENT_MAIN = io.raftbench.camunda.Loadgen

# Cluster peers (private IPs, cluster port) and client echo endpoints (private
# IPs, client port). Member ids are 0, 1, 2 -- the index in the peer list.
CLUSTER_PEERS = $(NODE1_PRIV):$(CLUSTER_PORT),$(NODE2_PRIV):$(CLUSTER_PORT),$(NODE3_PRIV):$(CLUSTER_PORT)
CLIENT_PEERS  = $(NODE1_PRIV):$(CLIENT_PORT),$(NODE2_PRIV):$(CLIENT_PORT),$(NODE3_PRIV):$(CLIENT_PORT)

KILL_NODE = pkill -9 -f '[C]amundaNode' 2>/dev/null; true
KILL_CLIENT = pkill -9 -f '[L]oadgen' 2>/dev/null; true
CLEAN_NODE = $(KILL_NODE); sleep 1; rm -rf $(NODE_DIR)/data; true

.PHONY: provision build push start stop client logs

## Install a JDK on every instance. The AMI ships none.
provision:
	for h in $(NODES) $(CLIENT); do \
		ssh $(SSH_OPTS) $(SSH_USER)@$$h \
			"sudo apt-get update -q && sudo apt-get install -y -q openjdk-25-jdk-headless && java -version" ; \
	done

## Build the node and loadgen, and collect all runtime jars into libs/.
build:
	./gradlew build

## Copy the jars to all instances. One libs/ dir serves both roles.
push:
	for h in $(NODES); do \
		ssh $(SSH_OPTS) $(SSH_USER)@$$h "mkdir -p $(NODE_DIR)/libs" && \
		scp $(SSH_OPTS) libs/*.jar $(SSH_USER)@$$h:$(NODE_DIR)/libs/ ; \
	done
	ssh $(SSH_OPTS) $(SSH_USER)@$(CLIENT) "mkdir -p $(CLIENT_DIR)/libs"
	scp $(SSH_OPTS) libs/*.jar $(SSH_USER)@$(CLIENT):$(CLIENT_DIR)/libs/

## Start one node per instance. All nodes bootstrap with the same member set
## (static membership), so the cluster forms on its own -- no init step.
start:
	for h in $(NODE1):0 $(NODE2):1 $(NODE3):2; do \
		host=$${h%%:*}; id=$${h##*:}; \
		ssh -n $(SSH_OPTS) $(SSH_USER)@$$host "$(CLEAN_NODE)" ; \
		ssh -n $(SSH_OPTS) $(SSH_USER)@$$host \
			"mkdir -p $(NODE_DIR) && cd $(NODE_DIR) && \
			 { nohup java -cp 'libs/*' $(JVM_OPENS) $(JVM_OPTS) \
			   $(NODE_MAIN) \
			   --member-id $$id \
			   --host 0.0.0.0 \
			   --cluster-port $(CLUSTER_PORT) \
			   --client-port $(CLIENT_PORT) \
			   --peers '$(CLUSTER_PEERS)' \
			   --client-peers '$(CLIENT_PEERS)' \
			   --data-dir $(NODE_DIR)/data \
			   --election-timeout-ms $(ELECTION_TIMEOUT_MS) \
			   --heartbeat-interval-ms $(HEARTBEAT_INTERVAL_MS) \
			   --flusher $(FLUSHER) \
			   --flush-delay-ms $(FLUSH_DELAY_MS) \
			   --segment-size-mb $(SEGMENT_SIZE_MB) \
			   --free-disk-space-mb $(FREE_DISK_SPACE_MB) \
			   > std.log 2>&1 < /dev/null & }" ; \
	done

stop:
	for h in $(NODES); do \
		ssh -n $(SSH_OPTS) $(SSH_USER)@$$h "$(KILL_NODE)" ; \
	done
	ssh -n $(SSH_OPTS) $(SSH_USER)@$(CLIENT) "$(KILL_CLIENT)"

## Run the load generator from the client box (override THREADS=n or RATE=n).
client:
	ssh -n $(SSH_OPTS) $(SSH_USER)@$(CLIENT) "$(KILL_CLIENT)"
	ssh -t $(SSH_OPTS) $(SSH_USER)@$(CLIENT) \
		"cd $(CLIENT_DIR) && java -cp 'libs/*' $(JVM_OPENS) \
		   $(CLIENT_MAIN) \
		   --peers '$(CLIENT_PEERS)' \
		   --mode $(MODE) --pace $(PACE) \
		   --thread_num $(THREADS) $(OPEN_FLAGS) \
		   --value_size $(VALUE_SIZE) \
		   --warmup $(WARMUP) --measure $(MEASURE) \
		   --drain_timeout $(DRAIN_TIMEOUT) \
		   $(HDR_FLAG) $(LOG_EACH_REQUEST_FLAG)"

logs:
	ssh $(SSH_OPTS) $(SSH_USER)@$(NODE1) "tail -n 100 -f $(NODE_DIR)/std.log"

# ---------------------------------------------------------------------------
# Rate sweep — see braft/Makefile's own sweep target comment.
SWEEP_RATES   ?= 1000 2000 5000 10000 20000 50000 100000 200000
SWEEP_WARMUP  ?= 10
SWEEP_MEASURE ?= 30
SWEEP_CSV     ?= camunda.csv
SWEEP_FLAGS   ?=

.PHONY: sweep
sweep:
	echo 'product,rate,achieved,p50,p90,p99,p999,max,dropped,lag' > $(SWEEP_CSV)
	../sweep/sweep.sh camunda . "$(abspath $(SWEEP_CSV))" $(SWEEP_WARMUP) $(SWEEP_MEASURE) \
		"$(SWEEP_FLAGS)" $(SWEEP_RATES)
