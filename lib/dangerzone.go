package lib

import (
	"github.com/beego/beego/v2/core/logs"
)

func DeletePKI(name string) error {
	logs.Info("Delete PKI: %s", name)
	// cmd := exec.Command("/bin/bash", "-c",
	// 	fmt.Sprintf(
	// 		"cd %s/scripts/ && "+
	// 			"./remove.sh %s", state.GlobalCfg.ScriptsPath, name))
	// cmd.Dir = state.GlobalCfg.OVConfigPath
	// output, err := cmd.CombinedOutput()
	// if err != nil {
	// 	logs.Debug(string(output))
	// 	logs.Error(err)
	// 	return err
	// }
	return nil
}

func InitPKI(name string) error {
	logs.Info("Init PKI: %s", name)
	// cmd := exec.Command("/bin/bash", "-c",
	// 	fmt.Sprintf(
	// 		"cd %s/scripts/ && "+
	// 			"./generate_ca_and_server_certs.sh %s", state.GlobalCfg.ScriptsPath, name))
	// cmd.Dir = state.GlobalCfg.OVConfigPath
	// output, err := cmd.CombinedOutput()
	// if err != nil {
	// 	logs.Debug(string(output))
	// 	logs.Error(err)
	// 	return err
	// }
	return nil
}

// func RestartContainer(name string) error {
// 	cmd := exec.Command("/bin/bash", "-c",
// 		fmt.Sprintf(
// 			"cd %s/scripts/ && "+
// 				"./restart.sh %s", state.GlobalCfg.ScriptsPath, name))
// 	cmd.Dir = state.GlobalCfg.OVConfigPath
// 	output, err := cmd.CombinedOutput()
// 	if err != nil {
// 		logs.Debug(string(output))
// 		logs.Error(err)
// 		return err
// 	}
// 	return nil
// }
