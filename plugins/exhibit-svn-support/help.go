package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode"
)

const productName = "HiMind SVN"

//go:embed assets/product-response-rules.json
var ruleData []byte

//go:embed assets/topics.pack.json
var topicData []byte

type supportArticle struct {
	Title   string `json:"title"`
	Product string `json:"product"`
	URL     string `json:"url,omitempty"`
	Text    string `json:"text"`
}

type supportReply struct {
	State        string           `json:"state"`
	Text         string           `json:"text,omitempty"`
	References   []supportArticle `json:"references,omitempty"`
	ReviewReason string           `json:"review_reason"`
}

type topicPack struct {
	Topics []struct {
		Product, Status, Title string
		Intents                []struct {
			Canonical string
			Examples  []string
		}
		Answer struct {
			Short  string
			Limits []string
		}
		References []struct{ Title, URL string }
	}
}

type ruleSet struct {
	Products []string
	Rules    []struct {
		Title, Answer string
		Questions     []string
		URL           string `json:"reference_url"`
	}
}

func normalized(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsPunct(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, text)
}

// Match only curated phrasings. Never send a report, project fact or message
// to a remote model. Ambiguous questions can still show relevant excerpts.
func lookup(question string) (string, []supportArticle, error) {
	var rules []ruleSet
	var pack topicPack
	if json.Unmarshal(ruleData, &rules) != nil || json.Unmarshal(topicData, &pack) != nil {
		return "", nil, errors.New("无法读取展项 SVN 帮助")
	}
	query := normalized(question)
	matches := func(example string) bool { return query != "" && query == normalized(example) }
	for _, set := range rules {
		if !slices.Contains(set.Products, productName) {
			continue
		}
		for _, rule := range set.Rules {
			if slices.ContainsFunc(rule.Questions, matches) && strings.HasPrefix(rule.URL, svnHelpRoot) {
				return rule.Answer, []supportArticle{{rule.Title, productName, rule.URL, rule.Answer}}, nil
			}
		}
	}
	for _, topic := range pack.Topics {
		if topic.Status != "approved" || topic.Product != productName {
			continue
		}
		for _, intent := range topic.Intents {
			if !matches(intent.Canonical) && !slices.ContainsFunc(intent.Examples, matches) {
				continue
			}
			refs := []supportArticle{}
			for _, ref := range topic.References {
				if strings.HasPrefix(ref.URL, svnHelpRoot) {
					refs = append(refs, supportArticle{ref.Title, productName, ref.URL, topic.Answer.Short})
				}
			}
			if len(refs) > 0 {
				return strings.Join(append([]string{topic.Answer.Short}, topic.Answer.Limits...), "\n"), refs, nil
			}
		}
	}
	excerpts := svnSupportArticles(productName)
	var refs []supportArticle
	for i, terms := range [][]string{{"仓库", "建库", "平面资源", "引擎", "unity", "ue"}, {"更新", "提交", "交接", "通知", "commit", "update"}, {"报错", "不可用", "失败", "错误", "账号", "凭据"}} {
		if slices.ContainsFunc(terms, func(t string) bool { return strings.Contains(query, t) }) {
			refs = append(refs, excerpts[i])
		}
	}
	return "", refs, nil
}

func previewSVNReply(question, projectFacts string) (supportReply, error) {
	question, projectFacts = strings.TrimSpace(question), strings.TrimSpace(projectFacts)
	if question == "" || len([]rune(question)) > 1500 || len([]rune(projectFacts)) > 3000 {
		return supportReply{}, errors.New("请填写 1 至 1500 字的问题，项目流程依据最多 3000 字")
	}
	body, refs, err := lookup(question)
	if err != nil {
		return supportReply{}, err
	}
	if projectFacts != "" {
		project := supportArticle{Title: "本次提供的项目流程确认", Product: productName, Text: projectFacts}
		refs = append([]supportArticle{project}, refs...)
		body = "按已确认的项目流程，" + projectFacts
	}
	if body == "" {
		return supportReply{State: "manual_review", References: refs, ReviewReason: "没有可直接答复的依据，请查看相关资料并向项目负责人确认。"}, nil
	}
	return supportReply{State: "draft", Text: body, References: refs,
		ReviewReason: "请按原问题核对草稿。未在项目流程中确认的仓库职责、权限、引擎、交接和通知规则交由项目负责人确认。"}, nil
}
