// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "@openzeppelin/contracts/token/ERC20/ERC20.sol";
import "@openzeppelin/contracts/token/ERC20/extensions/ERC20Burnable.sol";
import "@openzeppelin/contracts/token/ERC20/extensions/ERC20Pausable.sol";
import "@openzeppelin/contracts/access/AccessControl.sol";

/**
 * @title RWAToken
 * @dev ERC-20 token representing a tokenized real-world asset
 * Features:
 * - Mintable: Only authorized minters can create new tokens
 * - Burnable: Token holders can burn their tokens
 * - Pausable: Admin can pause all transfers in emergency
 * - Role-based access control
 */
contract RWAToken is ERC20, ERC20Burnable, ERC20Pausable, AccessControl {
    bytes32 public constant MINTER_ROLE = keccak256("MINTER_ROLE");
    bytes32 public constant PAUSER_ROLE = keccak256("PAUSER_ROLE");

    // Asset metadata
    string public assetType;
    string public assetID;
    uint256 public assetValuation;

    // Events
    event AssetValuationUpdated(uint256 oldValuation, uint256 newValuation);
    event TokensMinted(address indexed to, uint256 amount);
    event TokensBurned(address indexed from, uint256 amount);

    /**
     * @dev Constructor
     * @param name Token name
     * @param symbol Token symbol
     * @param _assetType Type of real-world asset
     * @param _assetID Unique identifier for the asset
     * @param _assetValuation Initial valuation of the asset
     * @param admin Address to receive admin role
     */
    constructor(
        string memory name,
        string memory symbol,
        string memory _assetType,
        string memory _assetID,
        uint256 _assetValuation,
        address admin
    ) ERC20(name, symbol) {
        assetType = _assetType;
        assetID = _assetID;
        assetValuation = _assetValuation;

        _grantRole(DEFAULT_ADMIN_ROLE, admin);
        _grantRole(MINTER_ROLE, admin);
        _grantRole(PAUSER_ROLE, admin);
    }

    /**
     * @dev Mints new tokens
     * @param to Address to receive tokens
     * @param amount Amount of tokens to mint
     */
    function mint(address to, uint256 amount) public onlyRole(MINTER_ROLE) {
        _mint(to, amount);
        emit TokensMinted(to, amount);
    }

    /**
     * @dev Burns tokens from the caller
     * @param amount Amount of tokens to burn
     */
    function burn(uint256 amount) public override {
        super.burn(amount);
        emit TokensBurned(msg.sender, amount);
    }

    /**
     * @dev Burns tokens from a specific account
     * @param account Account to burn from
     * @param amount Amount of tokens to burn
     */
    function burnFrom(address account, uint256 amount) public override {
        super.burnFrom(account, amount);
        emit TokensBurned(account, amount);
    }

    /**
     * @dev Pauses all token transfers
     */
    function pause() public onlyRole(PAUSER_ROLE) {
        _pause();
    }

    /**
     * @dev Unpauses all token transfers
     */
    function unpause() public onlyRole(PAUSER_ROLE) {
        _unpause();
    }

    /**
     * @dev Updates asset valuation
     * @param newValuation New valuation amount
     */
    function updateValuation(uint256 newValuation) public onlyRole(DEFAULT_ADMIN_ROLE) {
        uint256 oldValuation = assetValuation;
        assetValuation = newValuation;
        emit AssetValuationUpdated(oldValuation, newValuation);
    }

    /**
     * @dev Returns token price based on current valuation and supply
     */
    function tokenPrice() public view returns (uint256) {
        uint256 supply = totalSupply();
        if (supply == 0) return 0;
        return (assetValuation * 1e18) / supply;
    }

    // Required overrides
    function _update(address from, address to, uint256 value)
        internal
        override(ERC20, ERC20Pausable)
    {
        super._update(from, to, value);
    }
}
