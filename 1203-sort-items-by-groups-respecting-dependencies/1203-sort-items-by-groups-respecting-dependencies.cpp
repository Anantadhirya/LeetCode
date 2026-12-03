class Solution {
public:
    vector<int> sortItems(int n, int m, vector<int>& group, vector<vector<int>>& beforeItems) {
        // regrouping
        map<int, int> group_map;
        vector<vector<int>> groups;
        for(int i = 0; i < n; i++) {
            if(group[i] == -1) {
                group[i] = groups.size();
                groups.push_back({i});
            } else {
                if(!group_map.count(group[i])) {
                    group_map[group[i]] = groups.size();
                    groups.push_back({});
                }
                group[i] = group_map[group[i]];
                groups[group[i]].push_back(i);
            }
        }

        // in-group sort and groups dependency
        vector<vector<int>> sortedGroups;
        vector<set<int>> groupAfter(groups.size()), inGroupAfter(n);
        vector<int> cntGroupBefore(groups.size()), cntBefore(n);
        queue<int> independentGroups, independent;
        for(int i = 0; i < groups.size(); i++) {
            // in-group and inter-group dependencies
            for(auto j: groups[i]) {
                for(auto k: beforeItems[j]) {
                    if(group[k] == group[j]) {
                        inGroupAfter[k].insert(j);
                        cntBefore[j]++;
                    } else {
                        if(!groupAfter[group[k]].count(i)) cntGroupBefore[i]++;
                        groupAfter[group[k]].insert(i);
                    }
                }
                if(cntBefore[j] == 0) {
                    independent.push(j);
                }
            }
            if(cntGroupBefore[i] == 0) {
                independentGroups.push(i);
            }
            // in-group sort
            sortedGroups.push_back({});
            while(!independent.empty()) {
                sortedGroups.back().push_back(independent.front());
                for(auto j: inGroupAfter[independent.front()]) {
                    cntBefore[j]--;
                    if(cntBefore[j] == 0) independent.push(j);
                }
                independent.pop();
            }
            if(groups[i].size() != sortedGroups.back().size()) return {};
        }
        // for(int i = 0; i < groups.size(); i++) {
        //     cout << "group " << i << ":\n";
        //     for(auto j: groups[i]) {
        //         for(auto k: beforeItems[j]) {
        //             if(group[k] != group[j]) continue;
        //             cout << k << " -> " << j << "\n";
        //         }
        //     }
        //     for(auto j: sortedGroups[i]) cout << j << " ";
        //     cout << "\n";
        // }

        // for(int i = 0; i < groups.size(); i++) {
        //     cout << "group " << i << ":\n";
        //     for(auto j: groups[i]) {
        //         for(auto k: beforeItems[j]) {
        //             if(group[k] == group[j]) continue;
        //             cout << group[k] << " -> " << group[j] << "\n";
        //         }
        //     }
        // }
        // between groups sort
        vector<int> ans;
        while(!independentGroups.empty()) {
            for(auto i: sortedGroups[independentGroups.front()]) {
                ans.push_back(i);
            }
            for(auto i: groupAfter[independentGroups.front()]) {
                cntGroupBefore[i]--;
                if(cntGroupBefore[i] == 0) independentGroups.push(i);
            }
            independentGroups.pop();
        }
        return (ans.size() == n ? ans : vector<int>(0));
    }
};