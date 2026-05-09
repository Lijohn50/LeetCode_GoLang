int lengthOfLongestSubstring(string s) {

    int current_length = 0;
    int freq[256] = {0};
    int i = 0;
    int j = 0;    
    while(j < s.size()){
            
            if(freq[(unsigned char)s[j]] == 0){
                
                freq[(unsigned char)s[j]]++;
                j++;
                current_length = max(current_length, (j - i));
            }else{
                
                freq[(unsigned char)s[i]]--;
                i++;
            }
        }

        return current_length; 
    }
