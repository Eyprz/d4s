package encap

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/eyprz/d4s/api/internal/domain"
)

func TestManager_UpdatePolicy_MultiStream(t *testing.T) {
	// ==========================================
	// 1. 各ストリーム系統に対応するモックサーバの準備
	// ==========================================

	// メイン系統 (a系) のEncapが返す GET のレスポンス
	// 先頭のSIDが "fd77:aa::1" なので、a系ストリームと判定される
	mockMainStats := EncapResponse{
		Threads: []EncapThread{
			{Action: []EncapAction{{Addr: "239.0.137.113/32", Segs: []string{"fd77:aa::1", "fd77:ba::1", "fd77:ca::1", "fd77:ff::1"}}}},
		},
	}

	// サブ系統 (b系) のEncapが返す GET のレスポンス
	// 先頭のSIDが "fd77:ab::1" なので、b系ストリームと判定される
	mockSubBStats := EncapResponse{
		Threads: []EncapThread{
			{Action: []EncapAction{{Addr: "239.0.137.113/32", Segs: []string{"fd77:ab::1"}}}},
		},
	}

	// 受信したPOSTデータを検証するための変数
	var mainReceivedRoutes []EncapRoute
	var subBReceivedRoutes []EncapRoute

	// POSTリクエストが本当に届いたかをカウントする変数
	var mainPostCount int
	var subBPostCount int

	// ★ 強化された堅牢なモックハンドラ生成関数
	// GETのパス名が "/stats" でも "/show/srv6_h_encaps" でも動くようにパス文字列依存を排除
	createMockHandler := func(stats EncapResponse, received *[]EncapRoute, postCount *int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(stats)
				return
			}
			if r.Method == http.MethodPost {
				*postCount++ // POSTが届いたことを記録

				body, _ := io.ReadAll(r.Body)
				var req EncapAddRequest

				// JSON展開エラーを握りつぶさず、400 Bad Requestとして返す
				if err := json.Unmarshal(body, &req); err != nil {
					http.Error(w, "mock unmarshal error: "+err.Error(), http.StatusBadRequest)
					return
				}

				// 受け取ったRoutes要素を確実に追記する
				*received = append(*received, req.Routes...)
				w.WriteHeader(http.StatusOK)
				return
			}
			// GET / POST 以外は 404
			w.WriteHeader(http.StatusNotFound)
		}
	}

	// モックサーバの立ち上げ
	mainServer := httptest.NewServer(createMockHandler(mockMainStats, &mainReceivedRoutes, &mainPostCount))
	defer mainServer.Close()

	subBServer := httptest.NewServer(createMockHandler(mockSubBStats, &subBReceivedRoutes, &subBPostCount))
	defer subBServer.Close()

	// ==========================================
	// 2. テスト環境のセットアップ (State, Clients, Manager)
	// ==========================================
	clients := map[string]*Client{
		"encap_main":  {BaseURL: mainServer.URL, HTTPClient: mainServer.Client()},
		"encap_sub_b": {BaseURL: subBServer.URL, HTTPClient: subBServer.Client()},
	}

	state := domain.NewState()

	// テスト用のBGPノード情報を金庫に保存 (現実の構成を維持)
	// 第2オクテットの2文字目で系統を識別 ('a' -> メイン, 'b' -> サブB)
	state.SaveBGPNode(domain.BGPNodeInfo{
		NodeID:   "node1_switcher",
		Prefixes: []string{"fd77:aa::", "fd77:ab::"},
	})
	state.SaveBGPNode(domain.BGPNodeInfo{
		NodeID:   "node2_color_changer",
		Prefixes: []string{"fd77:ba::"},
	})
	state.SaveBGPNode(domain.BGPNodeInfo{
		NodeID:   "node3_decap",
		Prefixes: []string{"fd77:ff::"},
	})

	manager := NewManager(state, clients)

	// ==========================================
	// 3. テストの実行
	// ==========================================
	nodeIDs := []string{"node1_switcher", "node2_color_changer", "node3_decap"}
	err := manager.UpdatePolicy(context.Background(), nodeIDs)
	if err != nil {
		t.Fatalf("UpdatePolicy failed unexpectedly: %v", err)
	}

	// ==========================================
	// 4. 結果の検証
	// ==========================================

	// ★ POSTリクエスト自体が送信されたかの厳密チェック
	if mainPostCount == 0 {
		t.Fatalf("Main Encap server did not receive any POST request.")
	}

	// --- メイン系 (a系) の検証 ---
	// メイン系は全ノードを通るセグメントリストが適用されているか
	if len(mainReceivedRoutes) != 1 {
		t.Fatalf("Expected 1 route struct for main, got %d", len(mainReceivedRoutes))
	}
	expectedMainSegs := []string{"fd77:aa::1", "fd77:ba::1", "fd77:ff::1"}
	if len(mainReceivedRoutes[0].Segs) != len(expectedMainSegs) {
		t.Fatalf("Main Segs length: expected %d, got %d", len(expectedMainSegs), len(mainReceivedRoutes[0].Segs))
	}
	for i, seg := range expectedMainSegs {
		if mainReceivedRoutes[0].Segs[i] != seg {
			t.Errorf("Main Segs[%d]: expected %s, got %s", i, seg, mainReceivedRoutes[0].Segs[i])
		}
	}

	// --- サブB系 (b系) の検証 ---
	if subBPostCount == 0 {
		t.Fatalf("Sub B Encap server did not receive any POST request.")
	}

	// サブ系は Switcher を通過した時点で打ち切られるため、node1_switcher 分の fd77:ab:: のみが適用されているか
	if len(subBReceivedRoutes) != 1 {
		t.Fatalf("Expected 1 route struct for sub_b, got %d", len(subBReceivedRoutes))
	}
	expectedSubBSegs := []string{"fd77:ab::1"}
	if len(subBReceivedRoutes[0].Segs) != len(expectedSubBSegs) {
		t.Fatalf("Sub B Segs length: expected %d, got %d", len(expectedSubBSegs), len(subBReceivedRoutes[0].Segs))
	}
	for i, seg := range expectedSubBSegs {
		if subBReceivedRoutes[0].Segs[i] != seg {
			t.Errorf("Sub B Segs[%d]: expected %s, got %s", i, seg, subBReceivedRoutes[0].Segs[i])
		}
	}
}

func TestManager_UpdateSwitcherToDecapRoute(t *testing.T) {
	// ==========================================
	// 1. モックサーバの準備 (メインEncap用)
	// ==========================================
	// 現在のSegment Listとして、Switcherや古いConverterを通る状態を返す
	var mockActions []EncapAction
	for i := 1; i <= 8; i++ {
		mockActions = append(mockActions, EncapAction{
			// Addr: 239.0.137.113 〜 120 をシミュレート
			Addr: fmt.Sprintf("239.0.137.%d/32", 112+i),
			Segs: []string{
				fmt.Sprintf("fd77:aa::%d", i),
				fmt.Sprintf("fd77:da::%d", i),
				fmt.Sprintf("fd77:bb::%d", i),
				fmt.Sprintf("fd77:ca::%d", i),
				fmt.Sprintf("fd77:ff::%d", i),
			},
		})
	}
	mockStats := EncapResponse{
		Threads: []EncapThread{
			{Action: mockActions},
		},
	}

	var receivedRoutes []EncapRoute
	var postCount int

	mockHandler := func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(mockStats)
			return
		}
		if r.Method == http.MethodPost {
			postCount++
			body, _ := io.ReadAll(r.Body)
			var req EncapAddRequest
			if err := json.Unmarshal(body, &req); err != nil {
				http.Error(w, "mock unmarshal error: "+err.Error(), http.StatusBadRequest)
				return
			}
			receivedRoutes = append(receivedRoutes, req.Routes...)
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}

	server := httptest.NewServer(http.HandlerFunc(mockHandler))
	defer server.Close()

	// ==========================================
	// 2. テスト環境のセットアップ (State, Manager)
	// ==========================================
	clients := map[string]*Client{
		"encap_main": {BaseURL: server.URL, HTTPClient: server.Client()},
	}

	state := domain.NewState()

	// 金庫(State)にBGPノードとプレフィックスを保存
	// 途中で経路を "node_old_function" から "node_new_converter" に切り替える想定
	state.SaveBGPNode(domain.BGPNodeInfo{NodeID: "node_switcher_a", Prefixes: []string{"fd77:aa::", "fd77:ab::"}})
	state.SaveBGPNode(domain.BGPNodeInfo{NodeID: "node_switcher_d", Prefixes: []string{"fd77:da::", "fd77:db::"}})
	state.SaveBGPNode(domain.BGPNodeInfo{NodeID: "node_old_function", Prefixes: []string{"fd77:bb::"}})
	state.SaveBGPNode(domain.BGPNodeInfo{NodeID: "node_new_function", Prefixes: []string{"fd77:ba::"}})
	state.SaveBGPNode(domain.BGPNodeInfo{NodeID: "node_converter", Prefixes: []string{"fd77:ca::"}})
	state.SaveBGPNode(domain.BGPNodeInfo{NodeID: "node_decap", Prefixes: []string{"fd77:ff::"}})

	// 金庫(State)に現在のEncapのパス状態を保存 (末尾がDecapなのでメインストリームと判定される)
	state.SaveEncapPath(domain.EncapSFCPath{
		NodeID:      "encap_main",
		SegmentList: []string{"fd77:aa::1", "fd77:da::1", "fd77:bb::1", "fd77:ca::1", "fd77:ff::1"},
	})

	manager := NewManager(state, clients)

	// フロントエンドから渡ってくるであろう新しい経路
	nodeIDs := []string{"node_new_function", "node_converter", "node_decap"}

	// ==========================================
	// 3. テストの実行 (Dry Run モード)
	// ==========================================
	err := manager.UpdateSwitcherToDecapRoute(context.Background(), nodeIDs, true)
	if err != nil {
		t.Fatalf("UpdateSwitcherToDecapRoute (DryRun) failed: %v", err)
	}
	if postCount != 0 {
		t.Fatalf("Expected no POST requests during dry run, got %d", postCount)
	}

	// ==========================================
	// 4. テストの実行 (本番適用モード)
	// ==========================================
	err = manager.UpdateSwitcherToDecapRoute(context.Background(), nodeIDs, false)
	if err != nil {
		t.Fatalf("UpdateSwitcherToDecapRoute failed: %v", err)
	}

	// ==========================================
	// 5. 結果の検証
	// ==========================================
	if postCount == 0 {
		t.Fatalf("Expected POST request to be sent, but got none")
	}
	if len(receivedRoutes) != 8 {
		t.Fatalf("Expected 1 route, got %d", len(receivedRoutes))
	}

	// 【重要】
	// 前半部分 (Switcherより手前の "fd77:99::1") は保持され、
	// 後半部分が node_switcher("fd77:aa::1") -> node_new_converter("fd77:ca::1") -> node_decap("fd77:ff::1")
	// と正しく結合されているか検証します。
	for i := 0; i < 8; i++ {
		streamIndex := i + 1 // 1〜8
		expectedAddr := fmt.Sprintf("239.0.137.%d/32", 112+streamIndex)

		if receivedRoutes[i].Addr != expectedAddr {
			t.Errorf("Stream %d Addr: expected %s, got %s", streamIndex, expectedAddr, receivedRoutes[i].Addr)
		}

		expectedSegs := []string{
			fmt.Sprintf("fd77:aa::%d", streamIndex), // キープされたSwitcher_A
			fmt.Sprintf("fd77:da::%d", streamIndex), // キープされたSwitcher_D
			fmt.Sprintf("fd77:ba::%d", streamIndex), // 新しい 機能ノード
			fmt.Sprintf("fd77:ca::%d", streamIndex), // キープされたConverter
			fmt.Sprintf("fd77:ff::%d", streamIndex), // キープされたDecap
		}

		if len(receivedRoutes[i].Segs) != len(expectedSegs) {
			t.Fatalf("Stream %d Segs length: expected %d, got %d", streamIndex, len(expectedSegs), len(receivedRoutes[i].Segs))
		}

		for j, seg := range expectedSegs {
			if receivedRoutes[i].Segs[j] != seg {
				t.Errorf("Stream %d Seg[%d]: expected %s, got %s", streamIndex, j, seg, receivedRoutes[i].Segs[j])
			}
		}
	}
	t.Logf("New Segment List %v\n", receivedRoutes)
}
