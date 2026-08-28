package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/akaitigo/technology-atlas-skills/internal/skills"
	"github.com/akaitigo/technology-atlas-skills/internal/subject"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "エラー: %v\n", err)
		if errors.Is(err, skills.ErrApprovalRequired) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

type commonFlags struct {
	indexPath  string
	trustStore string
	target     string
	skillRoot  string
	stateRoot  string
	cacheDir   string
	offline    bool
	yes        bool
}

func bindCommon(set *flag.FlagSet, options *commonFlags) {
	set.StringVar(&options.indexPath, "index", "index/packages.json", "署名済みPackage Index")
	set.StringVar(&options.trustStore, "trust-store", "keys/trusted.json", "信頼する公開鍵")
	set.StringVar(&options.target, "target", "codex", "codex|claude-code|cursor|generic-agent-skills")
	set.StringVar(&options.skillRoot, "skill-root", "", "TargetのSkill Root（省略時はAdapter既定）")
	set.StringVar(&options.stateRoot, "state-root", "", "Installer State Directory")
	set.StringVar(&options.cacheDir, "cache-dir", "", "署名済みArtifact Cache")
	set.BoolVar(&options.offline, "offline", false, "Network/SourceへアクセスせずCacheだけを使う")
	set.BoolVar(&options.yes, "yes", false, "表示した変更計画を非対話で承認する")
}

func managerFrom(options commonFlags, input io.Reader, output io.Writer) *skills.Manager {
	return &skills.Manager{
		IndexPath: options.indexPath, TrustStore: options.trustStore,
		Target: options.target, SkillRoot: options.skillRoot,
		ExplicitSkillRoot: options.skillRoot != "",
		StateRoot:         options.stateRoot, CacheDir: options.cacheDir,
		Offline: options.offline, Yes: options.yes,
		In: input, Out: output,
	}
}

func run(args []string, input io.Reader, output, stderr io.Writer) error {
	if len(args) < 2 || args[0] != "skills" {
		return usageError()
	}
	command := args[1]
	if command == "generate" || command == "validate" {
		return runSubjectCommand(command, args[2:], output, stderr)
	}
	set := flag.NewFlagSet("atlas skills "+command, flag.ContinueOnError)
	set.SetOutput(stderr)
	var options commonFlags
	bindCommon(set, &options)
	all := set.Bool("all", false, "Index内の全Subjectを対象にする")
	if err := set.Parse(args[2:]); err != nil {
		return err
	}
	positionals := set.Args()
	manager := managerFrom(options, input, output)
	switch command {
	case "list":
		if len(positionals) != 0 {
			return fmt.Errorf("listにSubjectは指定しません")
		}
		return manager.List()
	case "install":
		if *all {
			if len(positionals) != 0 {
				return fmt.Errorf("install --allとSubjectは同時指定できません")
			}
			return manager.InstallAll()
		}
		if len(positionals) != 1 {
			return fmt.Errorf("使い方: atlas skills install [options] <subject> | --all")
		}
		return manager.Install(positionals[0], "", "install")
	case "update":
		if len(positionals) != 0 {
			return fmt.Errorf("updateにSubjectは指定しません")
		}
		return manager.Update()
	case "verify":
		if len(positionals) > 1 {
			return fmt.Errorf("使い方: atlas skills verify [subject]")
		}
		subject := ""
		if len(positionals) == 1 {
			subject = positionals[0]
		}
		return manager.Verify(subject)
	case "rollback":
		if len(positionals) != 2 {
			return fmt.Errorf("使い方: atlas skills rollback [options] <subject> <version>")
		}
		return manager.Install(positionals[0], positionals[1], "rollback")
	case "uninstall":
		if len(positionals) != 1 {
			return fmt.Errorf("使い方: atlas skills uninstall [options] <subject>")
		}
		return manager.Uninstall(positionals[0])
	default:
		return usageError()
	}
}

func runSubjectCommand(command string, args []string, output, stderr io.Writer) error {
	set := flag.NewFlagSet("atlas skills "+command, flag.ContinueOnError)
	set.SetOutput(stderr)
	atlasRoot := set.String("atlas", "", "固定Subject Atlas Release Directory")
	packageRoot := set.String("package", "", "検証するRouter Skill Package Directory")
	skillRoot := set.String("skill", "", "検証するPortable Agent Skill Directory")
	subjectID := set.String("subject", "", "英語kebab-caseのSubject ID")
	out := set.String("out", "", "新規Package出力先（既存Pathは上書きしない）")
	if err := set.Parse(args); err != nil {
		return err
	}
	if len(set.Args()) != 0 {
		return fmt.Errorf("位置引数は指定できません")
	}
	switch command {
	case "generate":
		if *atlasRoot == "" || *subjectID == "" || *out == "" || *packageRoot != "" || *skillRoot != "" {
			return fmt.Errorf("使い方: atlas skills generate --atlas <dir> --subject <id> --out <new-dir>")
		}
		if err := subject.Generate(*atlasRoot, *subjectID, *out); err != nil {
			return err
		}
		fmt.Fprintf(output, "Subject Skill生成済み: %s -> %s\n", *subjectID, *out)
		return nil
	case "validate":
		if *skillRoot != "" {
			if *atlasRoot != "" || *packageRoot != "" || *subjectID != "" || *out != "" {
				return fmt.Errorf("使い方: atlas skills validate --skill <dir>")
			}
			if err := subject.ValidateAgentSkill(*skillRoot); err != nil {
				return err
			}
			fmt.Fprintf(output, "Agent Skill形式検証済み: %s\n", *skillRoot)
			return nil
		}
		if *atlasRoot == "" || *packageRoot == "" || *subjectID != "" || *out != "" {
			return fmt.Errorf("使い方: atlas skills validate --atlas <dir> --package <dir>")
		}
		if err := subject.ValidatePackage(*atlasRoot, *packageRoot); err != nil {
			return err
		}
		fmt.Fprintf(output, "Subject Skill共通契約検証済み: %s\n", *packageRoot)
		return nil
	}
	return usageError()
}

func usageError() error {
	return fmt.Errorf("使い方: atlas skills list|generate|validate|install|update|verify|rollback|uninstall")
}
