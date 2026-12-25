package talos

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	machineapi "github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"

	"gantry/internal/domain"
	"gantry/internal/ports"
)

func (c *Client) Etcd(ctx context.Context, t ports.Target, controlPlanes []string) (domain.Etcd, error) {
	conn, err := c.conn(t)
	if err != nil {
		return domain.Etcd{}, err
	}
	out := domain.Etcd{Members: []domain.EtcdMember{}, Alarms: []domain.EtcdAlarm{}}

	type result struct {
		node   string
		status *machineapi.EtcdMemberStatus
	}
	results := make(chan result, len(controlPlanes))
	for _, node := range controlPlanes {
		go func() {
			resp, err := conn.EtcdStatus(client.WithNode(ctx, node))
			if err != nil || len(resp.GetMessages()) == 0 {
				results <- result{}
				return
			}
			results <- result{node, resp.GetMessages()[0].GetMemberStatus()}
		}()
	}

	var (
		members  []*machineapi.EtcdMember
		answered string
		lastErr  = error(domain.NewError(domain.CodeUnreachable, "No control plane node was found", nil))
	)
	// The first control plane that answers is enough for the member list. All are asked at once so that a
	// node that is down does not use up the whole timeout.
	type listing struct {
		node    string
		members []*machineapi.EtcdMember
		err     error
	}
	listings := make(chan listing, len(controlPlanes))
	for _, node := range controlPlanes {
		go func() {
			resp, err := conn.EtcdMemberList(client.WithNode(ctx, node), &machineapi.EtcdMemberListRequest{})
			if err == nil && len(resp.GetMessages()) == 0 {
				err = errors.New("empty response")
			}
			if err != nil {
				listings <- listing{err: translate(err)}
				return
			}
			listings <- listing{node: node, members: resp.GetMessages()[0].GetMembers()}
		}()
	}
	for range controlPlanes {
		l := <-listings
		if l.err == nil {
			members, answered, lastErr = l.members, l.node, nil
			break
		}
		lastErr = l.err
	}
	if lastErr != nil {
		return domain.Etcd{}, lastErr
	}

	statuses := map[uint64]result{}
	for range controlPlanes {
		if r := <-results; r.status != nil {
			statuses[r.status.GetMemberId()] = r
		}
	}
	names := map[uint64]string{}
	for _, m := range members {
		member := domain.EtcdMember{ID: fmt.Sprintf("%016x", m.GetId()), Hostname: m.GetHostname(), Learner: m.GetIsLearner()}
		names[m.GetId()] = m.GetHostname()
		if r, ok := statuses[m.GetId()]; ok {
			s := r.status
			// An alarm is reported as an error too, but the member is up; it is shown separately.
			member.Healthy = !slices.ContainsFunc(s.GetErrors(), func(e string) bool { return !strings.Contains(e, "alarm") })
			member.Leader = s.GetLeader() == m.GetId()
			member.DBSize, member.DBUsed = s.GetDbSize(), s.GetDbSizeInUse()
			member.Node, member.RaftIndex, member.Version = r.node, s.GetRaftIndex(), s.GetStorageVersion()
		}
		out.Members = append(out.Members, member)
	}
	slices.SortFunc(out.Members, func(a, b domain.EtcdMember) int { return strings.Compare(a.Hostname, b.Hostname) })

	if alarms, err := conn.EtcdAlarmList(client.WithNode(ctx, answered)); err == nil {
		for _, m := range alarms.GetMessages() {
			for _, a := range m.GetMemberAlarms() {
				out.Alarms = append(out.Alarms, domain.EtcdAlarm{Member: cmp.Or(names[a.GetMemberId()], fmt.Sprintf("%016x", a.GetMemberId())), Kind: a.GetAlarm().String()})
			}
		}
	}
	out.Available = true
	return out, nil
}
