const { expect } = require("chai");
const { ethers } = require("hardhat");

describe("RWAToken", function () {
  let rwaToken;
  let owner;
  let addr1;
  let addr2;

  beforeEach(async function () {
    [owner, addr1, addr2] = await ethers.getSigners();

    const RWAToken = await ethers.getContractFactory("RWAToken");
    rwaToken = await RWAToken.deploy(
      "Test RWA Token",
      "TRWA",
      "real_estate",
      "asset-test-001",
      ethers.parseEther("1000000"),
      owner.address
    );
    await rwaToken.waitForDeployment();
  });

  describe("Deployment", function () {
    it("Should set the right name and symbol", async function () {
      expect(await rwaToken.name()).to.equal("Test RWA Token");
      expect(await rwaToken.symbol()).to.equal("TRWA");
    });

    it("Should set the asset metadata", async function () {
      expect(await rwaToken.assetType()).to.equal("real_estate");
      expect(await rwaToken.assetID()).to.equal("asset-test-001");
      expect(await rwaToken.assetValuation()).to.equal(ethers.parseEther("1000000"));
    });

    it("Should grant roles to owner", async function () {
      const MINTER_ROLE = await rwaToken.MINTER_ROLE();
      const PAUSER_ROLE = await rwaToken.PAUSER_ROLE();
      
      expect(await rwaToken.hasRole(MINTER_ROLE, owner.address)).to.be.true;
      expect(await rwaToken.hasRole(PAUSER_ROLE, owner.address)).to.be.true;
    });
  });

  describe("Minting", function () {
    it("Should mint tokens to address", async function () {
      const amount = ethers.parseUnits("100", 18);
      await rwaToken.mint(addr1.address, amount);
      expect(await rwaToken.balanceOf(addr1.address)).to.equal(amount);
    });

    it("Should fail if non-minter tries to mint", async function () {
      const amount = ethers.parseUnits("100", 18);
      await expect(
        rwaToken.connect(addr1).mint(addr2.address, amount)
      ).to.be.reverted;
    });

    it("Should emit TokensMinted event", async function () {
      const amount = ethers.parseUnits("100", 18);
      await expect(rwaToken.mint(addr1.address, amount))
        .to.emit(rwaToken, "TokensMinted")
        .withArgs(addr1.address, amount);
    });
  });

  describe("Burning", function () {
    beforeEach(async function () {
      const amount = ethers.parseUnits("100", 18);
      await rwaToken.mint(addr1.address, amount);
    });

    it("Should burn tokens", async function () {
      const burnAmount = ethers.parseUnits("50", 18);
      await rwaToken.connect(addr1).burn(burnAmount);
      expect(await rwaToken.balanceOf(addr1.address)).to.equal(
        ethers.parseUnits("50", 18)
      );
    });

    it("Should emit TokensBurned event", async function () {
      const burnAmount = ethers.parseUnits("50", 18);
      await expect(rwaToken.connect(addr1).burn(burnAmount))
        .to.emit(rwaToken, "TokensBurned")
        .withArgs(addr1.address, burnAmount);
    });
  });

  describe("Pausable", function () {
    it("Should pause and unpause transfers", async function () {
      const amount = ethers.parseUnits("100", 18);
      await rwaToken.mint(addr1.address, amount);

      // Pause
      await rwaToken.pause();

      // Should fail to transfer when paused
      await expect(
        rwaToken.connect(addr1).transfer(addr2.address, amount)
      ).to.be.reverted;

      // Unpause
      await rwaToken.unpause();

      // Should succeed after unpause
      await rwaToken.connect(addr1).transfer(addr2.address, amount);
      expect(await rwaToken.balanceOf(addr2.address)).to.equal(amount);
    });
  });

  describe("Valuation", function () {
    it("Should update valuation", async function () {
      const newValuation = ethers.parseEther("2000000");
      await expect(rwaToken.updateValuation(newValuation))
        .to.emit(rwaToken, "AssetValuationUpdated")
        .withArgs(ethers.parseEther("1000000"), newValuation);
      
      expect(await rwaToken.assetValuation()).to.equal(newValuation);
    });

    it("Should calculate token price correctly", async function () {
      const amount = ethers.parseUnits("1000", 18);
      await rwaToken.mint(addr1.address, amount);

      const price = await rwaToken.tokenPrice();
      // Price should be assetValuation / totalSupply
      expect(price).to.be.gt(0);
    });
  });
});
