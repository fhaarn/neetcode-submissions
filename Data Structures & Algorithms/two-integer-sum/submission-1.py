class Solution:
    def twoSum(self, nums: List[int], target: int) -> List[int]:
        key = {}

        for i, num in enumerate(nums):
            need = target - num
            
            if need in key:
                return [key[need], i]
            
            key[num] = i
        
        return []