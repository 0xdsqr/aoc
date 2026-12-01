{ self, treefmt }:
{
  formatting = treefmt.config.build.check self;
}
