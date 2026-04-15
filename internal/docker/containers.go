package docker

import (
	"context"
	"fmt"
	"strings"
	"time"

	"fergalla.com/dockerbot/internal/apperrors"
	"github.com/containerd/errdefs"
	"github.com/moby/moby/client"
)

type ContainerInspectInfo struct {
	ID           string
	Name         string
	Image        string
	Created      time.Time
	Path         string
	Command      string
	State        string
	Health       string
	RestartCount int
	StartedAt    time.Time
	FinishedAt   time.Time
	Ports        map[string]string
	Mounts       []string
	Networks     []string
}

type ContainerBasicInfo struct {
	Name   string
	Image  string
	State  string
	Health string
}

func (d *DockerInfo) ListContainers() ([]ContainerBasicInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	containers, err := d.dockerClient.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return nil, err
	}
	var basicInfo []ContainerBasicInfo
	for _, c := range containers.Items {
		name := "unknown"
		if len(c.Names) > 0 {
			name = c.Names[0][1:]
		}
		image := c.Image
		state := c.State
		health := c.Health.Status
		basicInfo = append(basicInfo, ContainerBasicInfo{
			Name:   name,
			Image:  image,
			State:  string(state),
			Health: string(health),
		})
	}
	return basicInfo, nil
}

func (d *DockerInfo) GetContainerInfo(containerID string) (*ContainerInspectInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	containerJSON, err := d.dockerClient.ContainerInspect(ctx, containerID, client.ContainerInspectOptions{})
	if err != nil {
		if errdefs.IsNotFound(err) {
			return nil, apperrors.ErrContainerNotFound
		}
		return nil, err
	}
	c := containerJSON.Container
	info := &ContainerInspectInfo{
		Name:         strings.TrimPrefix(c.Name, "/"),
		Image:        c.Config.Image,
		ID:           c.ID,
		Path:         c.Path,
		Command:      c.Path + " " + strings.Join(c.Args, " "),
		State:        string(c.State.Status),
		Health:       "none",
		RestartCount: c.RestartCount,
		Created:      strToTime(c.Created),
		StartedAt:    strToTime(c.State.StartedAt),
		FinishedAt:   strToTime(c.State.FinishedAt),
	}

	if c.State.Health != nil {
		info.Health = string(c.State.Health.Status)
	}

	info.Ports = make(map[string]string)
	for port, bindings := range c.NetworkSettings.Ports {
		if len(bindings) > 0 {
			info.Ports[port.String()] = bindings[0].HostPort
		}
	}

	for _, m := range c.Mounts {
		info.Mounts = append(info.Mounts, m.Source+"->"+m.Destination)
	}

	for name := range c.NetworkSettings.Networks {
		info.Networks = append(info.Networks, name)
	}
	return info, nil
}

func (d *DockerInfo) ContainerAction(containerID string, action string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var err error
	switch action {

	case "start":
		_, err = d.dockerClient.ContainerStart(ctx, containerID, client.ContainerStartOptions{})

	case "stop":
		_, err = d.dockerClient.ContainerStop(ctx, containerID, client.ContainerStopOptions{})

	case "restart":
		_, err = d.dockerClient.ContainerRestart(ctx, containerID, client.ContainerRestartOptions{})

	case "pause":
		_, err = d.dockerClient.ContainerPause(ctx, containerID, client.ContainerPauseOptions{})

	case "unpause":
		_, err = d.dockerClient.ContainerUnpause(ctx, containerID, client.ContainerUnpauseOptions{})

	default:
		return fmt.Errorf("unknown docker action: %s", action)
	}
	if errdefs.IsNotFound(err) {
		return apperrors.ErrContainerNotFound
	} else {
		return err
	}
}
