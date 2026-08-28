# Security

Package IndexとArtifactの両方にEd25519署名を要求し、ArtifactはSHA-256 Digestも照合します。未署名、未知鍵、Digest不一致、安全でないArchive Path、Symlink、過大ArtifactはTarget Directoryへ触れる前に拒否します。

Security Testは防御、検証、教育用の隔離Fixtureだけを対象にします。第三者Environmentへの能動試験は行いません。

脆弱性報告には秘密、個人情報、未公開の第三者情報を含めず、Repository Ownerへ非公開で連絡してください。
