class Solution {
public:
    vector<vector<int>> findFarmland(vector<vector<int>>& land) {
        ios_base::sync_with_stdio(false); cin.tie(0);
        int n = land.size(), m = land[0].size();
        vector<vector<int>> ans;
        for(int i = 0; i < n; i++) {
            for(int j = 0; j < m; j++) {
                if(land[i][j]) ans.push_back({i, j, 0, 0});
                else continue;
                for(int k = i; k < n; k++) {
                    if(land[k][j]) ans.back()[2] = k;
                    else break;
                }
                for(int k = j; k < m; k++) {
                    if(land[i][k]) ans.back()[3] = k;
                    else break;
                }
                for(int ii = i; ii <= ans.back()[2]; ii++) {
                    for(int jj = j; jj <= ans.back()[3]; jj++) {
                        land[ii][jj] = 0;
                    }
                }
            }
        }
        return ans;
    }
};