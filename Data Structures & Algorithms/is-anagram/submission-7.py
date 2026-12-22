class Solution:
    def isAnagram(self, s: str, t: str) -> bool:
        if len(s)!=len(t):
            return False
        
        key = {}

        for i in s:
            key[i] = key.get(i, 0) + 1

        for i in t:
            key[i] = key.get(i, 0) - 1
            if key[i]<0:
                return False

        return True
            
        