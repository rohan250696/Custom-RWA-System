// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import "@openzeppelin/contracts/token/ERC20/extensions/ERC20Burnable.sol";
import "@openzeppelin/contracts/token/ERC20/extensions/ERC20Pausable.sol";
import "@openzeppelin/contracts/access/AccessControl.sol";

/**
 * @title MultiChainRWAToken
 * @dev Enhanced ERC-20 token for multi-chain RWA system
 * Features:
 * - Cross-chain metadata tracking
 * - Bridge support indicators
 * - Chain-specific configurations
 * - Enhanced compliance and KYC integration
 */
contract MultiChainRWAToken is ERC20, ERC20Burnable, ERC20Pausable, AccessControl {
    bytes32 public constant MINTER_ROLE = keccak256("MINTER_ROLE");
    bytes32 public constant PAUSER_ROLE = keccak256("PAUSER_ROLE");
    bytes32 public constant BRIDGE_ROLE = keccak256("BRIDGE_ROLE");
    bytes32 public constant COMPLIANCE_ROLE = keccak256("COMPLIANCE_ROLE");

    // Asset metadata
    string public assetType;
    string public assetID;
    uint256 public assetValuation;
    
    // Multi-chain support
    struct ChainDeployment {
        uint256 chainId;
        string chainName;
        address tokenAddress;
        bool isActive;
        uint256 totalSupplyOnChain;
    }
    
    mapping(uint256 => ChainDeployment) public chainDeployments;
    uint256[] public deployedChains;
    
    // Compliance
    mapping(address => bool) public kycVerified;
    bool public kycRequired;
    
    // Bridge tracking
    mapping(bytes32 => bool) public processedBridgeTransactions;
    
    // Events
    event AssetValuationUpdated(uint256 oldValuation, uint256 newValuation);
    event TokensMinted(address indexed to, uint256 amount, uint256 chainId);
    event TokensBurned(address indexed from, uint256 amount, uint256 chainId);
    event ChainDeploymentAdded(uint256 indexed chainId, string chainName, address tokenAddress);
    event ChainDeploymentDeactivated(uint256 indexed chainId);
    event KYCVerified(address indexed account);
    event KYCRevoked(address indexed account);
    event BridgeTransfer(bytes32 indexed transactionId, address indexed from, uint256 amount, uint256 destinationChainId);

    /**
     * @dev Constructor
     */
    constructor(
        string memory name,
        string memory symbol,
        string memory _assetType,
        string memory _assetID,
        uint256 _assetValuation,
        uint256 _currentChainId,
        address admin,
        bool _kycRequired
    ) ERC20(name, symbol) {
        assetType = _assetType;
        assetID = _assetID;
        assetValuation = _assetValuation;
        kycRequired = _kycRequired;

        _grantRole(DEFAULT_ADMIN_ROLE, admin);
        _grantRole(MINTER_ROLE, admin);
        _grantRole(PAUSER_ROLE, admin);
        _grantRole(COMPLIANCE_ROLE, admin);
        
        // Register current chain
        _addChainDeployment(_currentChainId, _getChainName(_currentChainId), address(this));
    }

    /**
     * @dev Mints new tokens with chain tracking
     */
    function mint(address to, uint256 amount) public onlyRole(MINTER_ROLE) {
        if (kycRequired) {
            require(kycVerified[to], "Recipient must be KYC verified");
        }
        
        _mint(to, amount);
        
        uint256 chainId = block.chainid;
        if (chainDeployments[chainId].isActive) {
            chainDeployments[chainId].totalSupplyOnChain += amount;
        }
        
        emit TokensMinted(to, amount, chainId);
    }

    /**
     * @dev Burns tokens with chain tracking
     */
    function burn(uint256 amount) public override {
        super.burn(amount);
        
        uint256 chainId = block.chainid;
        if (chainDeployments[chainId].isActive) {
            chainDeployments[chainId].totalSupplyOnChain -= amount;
        }
        
        emit TokensBurned(msg.sender, amount, chainId);
    }

    /**
     * @dev Prepare tokens for bridge transfer
     */
    function bridgeLock(uint256 amount, uint256 destinationChainId) public returns (bytes32) {
        require(amount > 0, "Amount must be greater than 0");
        require(chainDeployments[destinationChainId].isActive, "Destination chain not supported");
        
        // Burn tokens on source chain
        _burn(msg.sender, amount);
        
        // Generate unique transaction ID
        bytes32 transactionId = keccak256(abi.encodePacked(
            msg.sender,
            amount,
            block.chainid,
            destinationChainId,
            block.timestamp
        ));
        
        emit BridgeTransfer(transactionId, msg.sender, amount, destinationChainId);
        
        return transactionId;
    }

    /**
     * @dev Complete bridge transfer (mints on destination)
     */
    function bridgeUnlock(
        address to,
        uint256 amount,
        uint256 sourceChainId,
        bytes32 transactionId
    ) public onlyRole(BRIDGE_ROLE) {
        require(!processedBridgeTransactions[transactionId], "Transaction already processed");
        require(chainDeployments[sourceChainId].isActive, "Source chain not supported");
        
        processedBridgeTransactions[transactionId] = true;
        _mint(to, amount);
        
        emit TokensMinted(to, amount, block.chainid);
    }

    /**
     * @dev Add chain deployment information
     */
    function addChainDeployment(
        uint256 chainId,
        string memory chainName,
        address tokenAddress
    ) public onlyRole(DEFAULT_ADMIN_ROLE) {
        _addChainDeployment(chainId, chainName, tokenAddress);
    }

    function _addChainDeployment(uint256 chainId, string memory chainName, address tokenAddress) internal {
        if (!chainDeployments[chainId].isActive) {
            deployedChains.push(chainId);
        }
        
        chainDeployments[chainId] = ChainDeployment({
            chainId: chainId,
            chainName: chainName,
            tokenAddress: tokenAddress,
            isActive: true,
            totalSupplyOnChain: 0
        });
        
        emit ChainDeploymentAdded(chainId, chainName, tokenAddress);
    }

    /**
     * @dev Deactivate chain deployment
     */
    function deactivateChainDeployment(uint256 chainId) public onlyRole(DEFAULT_ADMIN_ROLE) {
        require(chainDeployments[chainId].isActive, "Chain not active");
        chainDeployments[chainId].isActive = false;
        emit ChainDeploymentDeactivated(chainId);
    }

    /**
     * @dev Verify KYC for an address
     */
    function verifyKYC(address account) public onlyRole(COMPLIANCE_ROLE) {
        kycVerified[account] = true;
        emit KYCVerified(account);
    }

    /**
     * @dev Revoke KYC for an address
     */
    function revokeKYC(address account) public onlyRole(COMPLIANCE_ROLE) {
        kycVerified[account] = false;
        emit KYCRevoked(account);
    }

    /**
     * @dev Batch KYC verification
     */
    function batchVerifyKYC(address[] memory accounts) public onlyRole(COMPLIANCE_ROLE) {
        for (uint256 i = 0; i < accounts.length; i++) {
            kycVerified[accounts[i]] = true;
            emit KYCVerified(accounts[i]);
        }
    }

    /**
     * @dev Update asset valuation
     */
    function updateValuation(uint256 newValuation) public onlyRole(DEFAULT_ADMIN_ROLE) {
        uint256 oldValuation = assetValuation;
        assetValuation = newValuation;
        emit AssetValuationUpdated(oldValuation, newValuation);
    }

    /**
     * @dev Get deployed chains count
     */
    function getDeployedChainsCount() public view returns (uint256) {
        return deployedChains.length;
    }

    /**
     * @dev Get chain deployment info
     */
    function getChainDeployment(uint256 chainId) public view returns (ChainDeployment memory) {
        return chainDeployments[chainId];
    }

    /**
     * @dev Get total supply across all chains
     */
    function getTotalSupplyAcrossChains() public view returns (uint256) {
        uint256 total = 0;
        for (uint256 i = 0; i < deployedChains.length; i++) {
            if (chainDeployments[deployedChains[i]].isActive) {
                total += chainDeployments[deployedChains[i]].totalSupplyOnChain;
            }
        }
        return total;
    }

    /**
     * @dev Calculate token price based on valuation and total supply
     */
    function tokenPrice() public view returns (uint256) {
        uint256 supply = getTotalSupplyAcrossChains();
        if (supply == 0) return 0;
        return (assetValuation * 1e18) / supply;
    }

    /**
     * @dev Override transfer to enforce KYC if required
     */
    function _update(address from, address to, uint256 value)
        internal
        override(ERC20, ERC20Pausable)
    {
        if (kycRequired && from != address(0) && to != address(0)) {
            require(kycVerified[from], "Sender must be KYC verified");
            require(kycVerified[to], "Recipient must be KYC verified");
        }
        super._update(from, to, value);
    }

    /**
     * @dev Helper to get chain name
     */
    function _getChainName(uint256 chainId) internal pure returns (string memory) {
        if (chainId == 1) return "Ethereum";
        if (chainId == 137) return "Polygon";
        if (chainId == 56) return "BSC";
        if (chainId == 42161) return "Arbitrum";
        if (chainId == 10) return "Optimism";
        return "Unknown";
    }

    function pause() public onlyRole(PAUSER_ROLE) {
        _pause();
    }

    function unpause() public onlyRole(PAUSER_ROLE) {
        _unpause();
    }
}
