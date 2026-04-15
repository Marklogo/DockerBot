package docker

import (
	"bytes"
	"context"
	"io"
	"strconv"
	"time"

	"fergalla.com/dockerbot/internal/apperrors"
	"github.com/containerd/errdefs"
	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/client"
)

func (d *DockerInfo) GetContainerLogs(containerID string, tail int) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	opts := client.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
	}
	if tail != 0 {
		opts.Tail = strconv.Itoa(tail)
	}

	reader, err := d.dockerClient.ContainerLogs(ctx, containerID, opts)
	if err != nil {
		if errdefs.IsNotFound(err) {
			return "", apperrors.ErrContainerNotFound
		} else {
			return "", err
		}
	}

	defer reader.Close()

	var stdoutBuf bytes.Buffer
	var stderrBuf bytes.Buffer

	_, err = stdcopy.StdCopy(&stdoutBuf, &stderrBuf, reader)
	if err != nil && err != io.EOF {
		return "", err
	}

	out := "\n\n⚠️ STDOUT:\n" + stdoutBuf.String()
	errOut := stderrBuf.String()

	if errOut != "" {
		out += "\n\n⚠️ STDERR:\n" + errOut
	}

	return out, nil
}
