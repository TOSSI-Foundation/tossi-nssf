// SPDX-FileCopyrightText: 2021 Open Networking Foundation <info@opennetworking.org>
// Copyright 2019 free5GC.org
// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
//
// SPDX-License-Identifier: Apache-2.0
//

package service

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"

	openapiLogger "github.com/TOSSI-Foundation/Tossi-libs/openapi/logger"
	"github.com/TOSSI-Foundation/Tossi-libs/openapi/models"
	"github.com/TOSSI-Foundation/Tossi-libs/util/http2_util"
	utilLogger "github.com/TOSSI-Foundation/Tossi-libs/util/logger"
	nssfContext "github.com/TOSSI-Foundation/tossi-nssf/context"
	"github.com/TOSSI-Foundation/tossi-nssf/factory"
	"github.com/TOSSI-Foundation/tossi-nssf/logger"
	"github.com/TOSSI-Foundation/tossi-nssf/metrics"
	"github.com/TOSSI-Foundation/tossi-nssf/nfregistration"
	"github.com/TOSSI-Foundation/tossi-nssf/nssaiavailability"
	"github.com/TOSSI-Foundation/tossi-nssf/nsselection"
	"github.com/TOSSI-Foundation/tossi-nssf/polling"
	"github.com/urfave/cli/v3"
)

type NSSF struct{}

type (
	// Config information.
	Config struct {
		cfg string
	}
)

var config Config

var nssfCLi = []cli.Flag{
	&cli.StringFlag{
		Name:     "cfg",
		Usage:    "nssf config file",
		Required: true,
	},
}

func (*NSSF) GetCliCmd() (flags []cli.Flag) {
	return nssfCLi
}

func (nssf *NSSF) Initialize(c *cli.Command) error {
	config = Config{
		cfg: c.String("cfg"),
	}

	absPath, err := filepath.Abs(config.cfg)
	if err != nil {
		logger.CfgLog.Errorw("Initialize failed", "error", err)
		return err
	}

	if err := factory.InitConfigFactory(absPath); err != nil {
		return err
	}

	nssf.setLogLevel()

	if err := factory.CheckConfigVersion(); err != nil {
		return err
	}

	factory.NssfConfig.CfgLocation = absPath

	factory.Configured = true
	nssfContext.InitNssfContext()
	return nil
}

func (nssf *NSSF) setLogLevel() {
	cfgLogger := factory.NssfConfig.Logger
	if cfgLogger == nil {
		logger.InitLog.Warnw("No log level in the configuration: using the default")
		return
	}

	utilLogger.ApplyLogSetting("NSSF", cfgLogger.NSSF, logger.InitLog, logger.SetLogLevel)
	utilLogger.ApplyLogSetting("OpenApi", cfgLogger.OpenApi, openapiLogger.OpenapiLog, openapiLogger.SetLogLevel)
	utilLogger.ApplyLogSetting("Util", cfgLogger.Util, utilLogger.UtilLog, utilLogger.SetLogLevel)
}

func (nssf *NSSF) Start() {
	logger.InitLog.Infow("Starting the NF services")

	router := utilLogger.NewGinWithZap(logger.GinLog)

	nssaiavailability.AddService(router)
	nsselection.AddService(router)

	go metrics.InitMetrics()

	self := nssfContext.NSSF_Self()
	addr := fmt.Sprintf("%s:%d", self.BindingIPv4, self.SBIPort)

	plmnConfigChan := make(chan []models.PlmnId, 1)
	ctx, cancelServices := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		polling.StartPollingService(ctx, factory.NssfConfig.Configuration.WebuiUri, plmnConfigChan)
	}()
	if factory.NssfConfig.Configuration.EnableNfLoadReport {
		cpus := nfregistration.EnableLoadReport(factory.NssfConfig.Configuration.NfLoadCpus)
		logger.InitLog.Infow("NF load is reported in the NRF heartbeat, as a percentage of the CPUs", "cpus", cpus)
	}
	go func() {
		defer wg.Done()
		nfregistration.StartNfRegistrationService(ctx, plmnConfigChan)
	}()

	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signalChannel
		nssf.Terminate(cancelServices, &wg)
		os.Exit(0)
	}()

	sslLog := filepath.Dir(factory.NssfConfig.CfgLocation) + "/sslkey.log"
	server, err := http2_util.NewServer(addr, sslLog, router)

	if server == nil {
		logger.InitLog.Errorw("Initialize HTTP server failed", "error", err)
		return
	}

	if err != nil {
		logger.InitLog.Warnw("SBI server could not be set up", "error", err)
	}

	serverScheme := factory.NssfConfig.Configuration.Sbi.Scheme
	switch serverScheme {
	case "http":
		err = server.ListenAndServe()
	case "https":
		err = server.ListenAndServeTLS(self.PEM, self.Key)
	default:
		logger.InitLog.Fatalw("HTTP server setup failed: invalid server scheme", "server_scheme", utilLogger.Text(serverScheme))
		return
	}

	if err != nil {
		logger.InitLog.Fatalw("HTTP server setup failed", "error", err)
	}
}

func (nssf *NSSF) Terminate(cancelServices context.CancelFunc, wg *sync.WaitGroup) {
	logger.InitLog.Infow("TossiCore NSSF stopping")
	cancelServices()
	nfregistration.DeregisterNF()
	wg.Wait()
	logger.InitLog.Infow("TossiCore NSSF stopped")
}
