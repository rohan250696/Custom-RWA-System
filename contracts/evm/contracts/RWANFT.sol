// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "@openzeppelin/contracts/token/ERC721/ERC721.sol";
import "@openzeppelin/contracts/token/ERC721/extensions/ERC721URIStorage.sol";
import "@openzeppelin/contracts/token/ERC721/extensions/ERC721Burnable.sol";
import "@openzeppelin/contracts/access/AccessControl.sol";

/**
 * @title RWANFT
 * @dev ERC-721 NFT representing a unique real-world asset
 * Each NFT represents ownership or fractional ownership of a physical asset
 */
contract RWANFT is ERC721, ERC721URIStorage, ERC721Burnable, AccessControl {
    bytes32 public constant MINTER_ROLE = keccak256("MINTER_ROLE");

    uint256 private _nextTokenId;

    // Asset metadata mapping
    mapping(uint256 => AssetMetadata) public assetMetadata;

    struct AssetMetadata {
        string assetType;
        string assetID;
        uint256 valuation;
        string documentHash;
        uint256 mintedAt;
    }

    // Events
    event NFTMinted(address indexed to, uint256 indexed tokenId, string assetID);
    event AssetValuationUpdated(uint256 indexed tokenId, uint256 oldValuation, uint256 newValuation);

    /**
     * @dev Constructor
     * @param admin Address to receive admin role
     */
    constructor(address admin) ERC721("RWA NFT", "RWANFT") {
        _grantRole(DEFAULT_ADMIN_ROLE, admin);
        _grantRole(MINTER_ROLE, admin);
    }

    /**
     * @dev Mints a new NFT representing a real-world asset
     * @param to Address to receive the NFT
     * @param uri Token URI (metadata)
     * @param _assetType Type of asset
     * @param _assetID Unique asset identifier
     * @param _valuation Asset valuation
     * @param _documentHash Hash of asset documents
     */
    function safeMint(
        address to,
        string memory uri,
        string memory _assetType,
        string memory _assetID,
        uint256 _valuation,
        string memory _documentHash
    ) public onlyRole(MINTER_ROLE) returns (uint256) {
        uint256 tokenId = _nextTokenId++;
        _safeMint(to, tokenId);
        _setTokenURI(tokenId, uri);

        assetMetadata[tokenId] = AssetMetadata({
            assetType: _assetType,
            assetID: _assetID,
            valuation: _valuation,
            documentHash: _documentHash,
            mintedAt: block.timestamp
        });

        emit NFTMinted(to, tokenId, _assetID);
        return tokenId;
    }

    /**
     * @dev Updates the valuation of an asset
     * @param tokenId Token ID
     * @param newValuation New valuation
     */
    function updateValuation(uint256 tokenId, uint256 newValuation) 
        public 
        onlyRole(DEFAULT_ADMIN_ROLE) 
    {
        require(_ownerOf(tokenId) != address(0), "Token does not exist");
        uint256 oldValuation = assetMetadata[tokenId].valuation;
        assetMetadata[tokenId].valuation = newValuation;
        emit AssetValuationUpdated(tokenId, oldValuation, newValuation);
    }

    /**
     * @dev Gets asset metadata for a token
     * @param tokenId Token ID
     */
    function getAssetMetadata(uint256 tokenId) public view returns (AssetMetadata memory) {
        require(_ownerOf(tokenId) != address(0), "Token does not exist");
        return assetMetadata[tokenId];
    }

    // Required overrides
    function tokenURI(uint256 tokenId)
        public
        view
        override(ERC721, ERC721URIStorage)
        returns (string memory)
    {
        return super.tokenURI(tokenId);
    }

    function supportsInterface(bytes4 interfaceId)
        public
        view
        override(ERC721, ERC721URIStorage, AccessControl)
        returns (bool)
    {
        return super.supportsInterface(interfaceId);
    }
}
