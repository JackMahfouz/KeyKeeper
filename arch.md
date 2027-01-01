# what is KeyKeeper:
- KeyKeeper is a key value database that allows for faster append faster read, disk is a default storage not just in memory

# KeyKeeper structure:
- a in memory SSTable to hold all you keys and value
- LSMTree for on disk information management
- Journal to keep the data always consistent
- simple QL for easier push and pop
- Custom Config


# Beta version:
- in memory key value map [DONE]
- QL [DONE] [BASIC]
- TTL 

# Version 1.*:
- SSTable
- LSMTree
- concurrent ops

# Version 2.*:
- Journal

# Version 3.*:
- Custom Config
- advance QL (REGEX)